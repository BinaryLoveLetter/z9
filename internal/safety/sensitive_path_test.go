package safety

import "testing"

func TestIsSensitivePath(t *testing.T) {
	fc := DefaultFileChecker()
	fc.WritableRoots = []string{"/home/user/project"}

	tests := []struct {
		name string
		path string
		want bool
	}{
		{"etc_passwd", "/etc/passwd", true},
		{"etc_shadow", "/etc/shadow", true},
		{"root_ssh", "/root/.ssh/id_rsa", true},
		{"normal_project", "/home/user/project/src/main.go", false},
		{"empty", "", false},
		{"home_dir", "/home/user/project", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fc.IsSensitivePath(tt.path); got != tt.want {
				t.Errorf("IsSensitivePath(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestIsSensitivePath_NilReceiver(t *testing.T) {
	var fc *FileChecker
	if fc.IsSensitivePath("/etc/passwd") != false {
		t.Error("nil FileChecker should return false")
	}
}
