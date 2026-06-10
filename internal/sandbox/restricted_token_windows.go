//go:build windows

package sandbox

import (
	"fmt"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	disableMaxPrivilege = 0x1
)

var (
	modadvapi32               = windows.NewLazySystemDLL("advapi32.dll")
	procCreateRestrictedToken = modadvapi32.NewProc("CreateRestrictedToken")
)

func applyWindowsRestrictedToken(cmd *exec.Cmd, config Config) (func(), error) {
	if cmd == nil {
		return nil, nil
	}
	restricted, err := createRestrictedPrimaryToken(config)
	if err != nil {
		return nil, fmt.Errorf("create windows restricted token: %w", err)
	}
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Token = syscall.Token(restricted)
	cmd.SysProcAttr.CreationFlags |= windows.CREATE_NEW_PROCESS_GROUP

	return func() {
		if cmd.SysProcAttr != nil && cmd.SysProcAttr.Token == syscall.Token(restricted) {
			cmd.SysProcAttr.Token = 0
		}
		_ = restricted.Close()
	}, nil
}

func createRestrictedPrimaryToken(config Config) (windows.Token, error) {
	var current windows.Token
	access := uint32(windows.TOKEN_DUPLICATE | windows.TOKEN_QUERY | windows.TOKEN_ASSIGN_PRIMARY | windows.TOKEN_ADJUST_DEFAULT | windows.TOKEN_ADJUST_SESSIONID)
	if err := windows.OpenProcessToken(windows.CurrentProcess(), access, &current); err != nil {
		return 0, err
	}
	defer func() { _ = current.Close() }()

	denyOnly, err := denyOnlySIDs(current)
	if err != nil {
		return 0, err
	}

	var restricted windows.Token
	restrict, err := restrictingSIDs(current, config)
	if err != nil {
		return 0, err
	}

	if err := createRestrictedToken(current, disableMaxPrivilege, denyOnly, nil, restrict, &restricted); err != nil {
		return 0, err
	}
	if err := setMediumIntegrity(restricted); err != nil {
		_ = restricted.Close()
		return 0, err
	}
	return restricted, nil
}

func denyOnlySIDs(token windows.Token) ([]windows.SIDAndAttributes, error) {
	groups, err := token.GetTokenGroups()
	if err != nil {
		return nil, err
	}
	adminSID, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return nil, err
	}
	powerUsersSID, err := windows.CreateWellKnownSid(windows.WinBuiltinPowerUsersSid)
	if err != nil {
		return nil, err
	}
	accountOpsSID, err := windows.CreateWellKnownSid(windows.WinBuiltinAccountOperatorsSid)
	if err != nil {
		return nil, err
	}

	targets := []*windows.SID{adminSID, powerUsersSID, accountOpsSID}
	out := make([]windows.SIDAndAttributes, 0, len(targets))
	for _, group := range groups.AllGroups() {
		if group.Sid == nil {
			continue
		}
		for _, target := range targets {
			if group.Sid.Equals(target) {
				copied, err := group.Sid.Copy()
				if err != nil {
					return nil, err
				}
				out = append(out, windows.SIDAndAttributes{Sid: copied})
				break
			}
		}
	}
	return out, nil
}

func restrictingSIDs(token windows.Token, config Config) ([]windows.SIDAndAttributes, error) {
	user, err := token.GetTokenUser()
	if err != nil {
		return nil, err
	}
	userSID, err := user.User.Sid.Copy()
	if err != nil {
		return nil, err
	}
	worldSID, err := windows.CreateWellKnownSid(windows.WinWorldSid)
	if err != nil {
		return nil, err
	}
	restrictedSID, err := windows.CreateWellKnownSid(windows.WinRestrictedCodeSid)
	if err != nil {
		return nil, err
	}
	authSID, err := windows.CreateWellKnownSid(windows.WinAuthenticatedUserSid)
	if err != nil {
		return nil, err
	}
	out := []windows.SIDAndAttributes{
		{Sid: userSID},
		{Sid: worldSID},
		{Sid: restrictedSID},
		{Sid: authSID},
	}
	if config.NetworkAllowed {
		networkSID, err := windows.CreateWellKnownSid(windows.WinNetworkSid)
		if err == nil {
			out = append(out, windows.SIDAndAttributes{Sid: networkSID})
		}
	}
	return out, nil
}

func setMediumIntegrity(token windows.Token) error {
	mediumSID, err := windows.CreateWellKnownSid(windows.WinMediumLabelSid)
	if err != nil {
		return err
	}
	label := windows.Tokenmandatorylabel{
		Label: windows.SIDAndAttributes{
			Sid:        mediumSID,
			Attributes: windows.SE_GROUP_INTEGRITY,
		},
	}
	return windows.SetTokenInformation(token, windows.TokenIntegrityLevel, (*byte)(unsafe.Pointer(&label)), label.Size()) // #nosec G103 -- Windows API requires passing a pointer to TOKEN_MANDATORY_LABEL.
}

func createRestrictedToken(
	existing windows.Token,
	flags uint32,
	disable []windows.SIDAndAttributes,
	deletePrivileges []windows.LUIDAndAttributes,
	restrict []windows.SIDAndAttributes,
	newToken *windows.Token,
) error {
	var disablePtr *windows.SIDAndAttributes
	if len(disable) > 0 {
		disablePtr = &disable[0]
	}
	var deletePtr *windows.LUIDAndAttributes
	if len(deletePrivileges) > 0 {
		deletePtr = &deletePrivileges[0]
	}
	var restrictPtr *windows.SIDAndAttributes
	if len(restrict) > 0 {
		restrictPtr = &restrict[0]
	}

	r1, _, err := procCreateRestrictedToken.Call(
		uintptr(existing),
		uintptr(flags),
		uintptr(len(disable)),
		uintptr(unsafe.Pointer(disablePtr)), // #nosec G103 -- Windows API requires pointer arrays for SID attributes.
		uintptr(len(deletePrivileges)),
		uintptr(unsafe.Pointer(deletePtr)), // #nosec G103 -- Windows API requires pointer arrays for LUID attributes.
		uintptr(len(restrict)),
		uintptr(unsafe.Pointer(restrictPtr)), // #nosec G103 -- Windows API requires pointer arrays for SID attributes.
		uintptr(unsafe.Pointer(newToken)),    // #nosec G103 -- Windows API writes the restricted token handle through this pointer.
	)
	if r1 == 0 {
		if err != syscall.Errno(0) {
			return err
		}
		return syscall.EINVAL
	}
	return nil
}
