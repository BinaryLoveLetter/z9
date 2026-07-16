package tools

// ============================================================================
// 工具描述精细化
// 参考: Claude Code Tool.prompt() + Codex ToolSpec.description
// 目标: 每个工具 200+ 字详细描述，帮助 LLM 正确使用
// ============================================================================

// ToolDescriptions 工具描述映射
// #nosec G101 -- descriptions mention credentials conceptually but do not contain secret values.
var ToolDescriptions = map[string]string{
	"read": `Read the contents of a file from the filesystem.

Use this tool to:
- Understand existing code before making changes
- Check configuration files and their values
- Read test files to understand expected behavior
- Examine error logs and debug output

The file content is returned with line numbers for easy reference.
Always read a file before editing it to understand the current state.

Important:
- Binary files will return an error
- Very large files should be read in chunks using offset/limit
- The path can be absolute or relative to the working directory`,

	"write": `Write content to a file, creating it if it doesn't exist or overwriting if it does.

Use this tool to:
- Create new files
- Completely rewrite existing files
- Generate code from scratch

Important:
- This will OVERWRITE the entire file content
- For partial edits, use the edit tool instead
- Always read the file first to understand the current state
- The path can be absolute or relative to the working directory

WARNING: This is a destructive operation. Make sure you have the right file path.`,

	"edit": `Make targeted edits to a file by replacing specific text.

Use this tool to:
- Fix bugs in existing code
- Add new code to specific locations
- Update configuration values
- Refactor specific sections

The edit requires:
- old_text: The exact text to find and replace (must be unique in the file)
- new_text: The replacement text

Important:
- The old_text must be EXACT (including whitespace and indentation)
- If old_text appears multiple times, the edit will fail
- For large changes, consider using write tool instead
- Always read the file first to see the current content`,

	"patch": `Apply a patch to a file using unified diff format.

Use this tool to:
- Apply multiple changes to a file at once
- Apply changes from code reviews
- Apply patches from version control

The patch should be in unified diff format:
--- a/file.go
+++ b/file.go
@@ -1,3 +1,4 @@
 line1
+new line
 line2

Important:
- The patch must be valid unified diff format
- Context lines must match exactly
- This is useful for applying multiple related changes`,

	"bash": `Execute a shell command in the working directory.

Use this tool to:
- Run build commands (go build, npm run build)
- Run tests (go test, npm test)
- Execute git commands
- Run any shell command

Important:
- Commands run in the working directory
- Use && to chain multiple commands
- For long-running commands, consider timeout
- Be careful with destructive commands (rm, mv)
- Always check the output for errors

Common commands:
- go test ./... - Run all Go tests
- go build ./... - Build all Go packages
- npm install - Install dependencies
- git status - Check git status`,

	"grep": `Search for patterns in files using regular expressions.

Use this tool to:
- Find all occurrences of a function or variable
- Search for error messages
- Find configuration values
- Locate specific code patterns

The search supports:
- Regular expressions
- File type filtering
- Case-sensitive/insensitive search
- Context lines around matches

Important:
- Returns file paths and matching lines
- Use glob to filter by file pattern
- Results are limited to prevent overwhelming output`,

	"glob": `Find files matching a glob pattern.

Use this tool to:
- Find all Go files: **/*.go
- Find test files: **/*_test.go
- Find config files: **/*.json, **/*.yaml
- List directory contents

Common patterns:
- *.go - All Go files in current directory
- **/*.go - All Go files recursively
- src/**/*.ts - All TypeScript files in src
- **/*test* - All files with "test" in name

Important:
- Returns file paths only (not content)
- Use read tool to view file contents
- Patterns are relative to working directory`,

	"ls": `List directory contents with file details.

Use this tool to:
- See what files exist in a directory
- Check file sizes and dates
- Understand project structure
- Navigate the file system

Returns:
- File/directory names
- File sizes
- Modification dates
- Permissions

Important:
- Shows hidden files (starting with .)
- Use path parameter to list specific directory
- Default is current working directory`,

	"ast": `Search code using AST (Abstract Syntax Tree) analysis.

Use this tool to:
- Find function definitions
- Find type definitions
- Find all usages of a function
- Understand code structure

Supported queries:
- func:FunctionName - Find function definitions
- type:TypeName - Find type definitions
- call:FunctionName - Find function calls
- ref:VariableName - Find variable references

Important:
- Only works with Go code currently
- More accurate than text search for code
- Returns structured results with locations`,

	"browser": `Interact with a web browser for testing and automation.

Use this tool to:
- Take screenshots of web pages
- Navigate to URLs
- Click elements
- Type text into forms
- Read page content

Actions:
- screenshot: Capture current page
- navigate: Go to URL
- click: Click element by selector
- type: Type text into element
- read: Get page text content

Important:
- Requires Chrome/Chromium installed
- Useful for testing web applications
- Can be used for visual verification`,

	"desktop": `Interact with the desktop environment.

Use this tool to:
- Take screenshots of the desktop
- Open applications
- Automate desktop tasks
- Interact with native apps

This is a platform-specific tool:
- Windows: Uses Windows API
- macOS: Uses AppleScript
- Linux: Uses X11/Wayland

Important:
- May require elevated permissions
- Results vary by platform
- Use with caution for destructive actions`,

	"git_status": `Show the working tree status.

Use this tool to:
- See which files are modified, added, or deleted
- Check if there are uncommitted changes
- See which branch you're on
- Check if you're ahead/behind remote

Returns:
- Current branch name
- List of changed files with status
- Ahead/behind count (if tracking remote)

Important:
- This is a read-only operation
- Use before committing to see what will be committed
- Use after operations to verify changes`,

	"git_diff": `Show changes between commits, working tree, etc.

Use this tool to:
- See what changed in the working tree
- See staged changes (before commit)
- See changes in a specific file
- Review code before committing

Options:
- staged: Show staged changes (ready to commit)
- file: Show changes in specific file only

Important:
- This is a read-only operation
- Use before committing to review changes
- Large diffs may be truncated`,

	"git_commit": `Record changes to the repository.

Use this tool to:
- Save staged changes with a message
- Create a snapshot of current state
- Document what changed and why

Options:
- message: Required commit message
- add_all: Stage all changes before commit

Important:
- This is a write operation
- Commit message should be descriptive
- Follow conventional commit format: type(scope): description
- Common types: feat, fix, docs, style, refactor, test, chore`,

	"git_log": `Show commit logs.

Use this tool to:
- See recent commit history
- Find specific commits
- Understand project history
- See who made changes

Options:
- limit: Number of commits to show (default 10)
- oneline: Use compact one-line format

Important:
- This is a read-only operation
- Shows most recent commits first
- Use to understand context before making changes`,

	"git_branch": `List, create, or delete branches.

Use this tool to:
- See all branches (list)
- Create new feature branches (create)
- Switch between branches (switch)
- Delete merged branches (delete)

Actions:
- list: Show all branches (default)
- create: Create and switch to new branch
- switch: Switch to existing branch
- delete: Delete merged branch

Important:
- Cannot delete current branch
- Cannot delete unmerged branches (use -D to force)
- Create branches for features/fixes`,

	"think": `Use the tool to think/reason about a task before taking action.

Use this tool to:
- Analyze a complex problem step by step
- Plan your approach before writing code
- Consider different solutions and their trade-offs
- Reflect on potential issues or edge cases

The thinking content is used for local reasoning and visible output is summarized.

Important:
- This tool does not modify any files
- Use it when you need to reason through complex problems
- Visible tool output redacts the raw thought text`,

	"todo": `Create and manage a structured task list for your current coding session.

Use this tool to:
- Create a structured task list for complex multi-step tasks
- Track progress on long-running tasks
- Break down large tasks into smaller, manageable steps
- Mark tasks as completed when done

Task states:
- pending: Not started
- in_progress: Currently working on
- completed: Finished

Important:
- Use for tasks with 3+ steps
- Update task status as you work
- Keep tasks focused and actionable`,

	"web_search": `Search the web for information.

Use this tool to:
- Search for documentation or examples
- Find solutions to problems
- Look up API references
- Research best practices

Important:
- Returns search results with links
- Use web_fetch to access specific pages
- Search results may be cached`,

	"web_fetch": `Fetch content from a URL.

Use this tool to:
- Read documentation pages
- Fetch API responses
- Download files
- Access web resources

Important:
- Returns raw content (HTML, JSON, text)
- Response limited to 1MB
- Some URLs may require authentication`,

	"research_report_submit": `Submit a structured research report for independent completion validation.

Use this tool only after collecting real evidence with successful read-only tools. Separate observed facts from inferences, identify missing data, synthesize patterns and limitations, and provide evidence-backed recommendations.

Submit these complete shapes:
- coverage item: {area, summary, evidence_refs}
- fact or inference item: {statement, evidence_refs}
- sample item: {title, observation, evidence_refs, and at least one of stable_id, permalink, evidence_locator}; evidence_locator uses <evidence_ref>#<locator>
- recommendation item: {type, action, rationale, evidence_refs}

For creator or account analysis, coverage must include the five canonical area values profile, content_samples, performance_patterns, audience, and next_content. Submit at least 5 distinct content samples, or the higher number required by the user or current completion contract. Include at least one recommendation with type=next_content.

Important:
- evidence_refs must contain real successful tool call IDs from the current task run, including its continuation attempts
- Never submit page source, cookies, tokens, credentials, or full private URLs
- Calling this tool does not guarantee completion; Alaric verifies coverage, evidence, synthesis, and recommendations independently
- If validation reports gaps, collect only the missing evidence and submit again`,

	"search_replace": `Search and replace text in a file.

Use this tool to:
- Fix specific bugs in code
- Update configuration values
- Make targeted edits
- Refactor specific sections

Important:
- old_text must be unique in the file
- Only replaces the first occurrence
- Use read tool first to see current content`,

	"create_directory": `Create a new directory.

Use this tool to:
- Create project structure
- Organize files
- Set up new modules

Important:
- Creates parent directories if needed
- Path relative to working directory`,

	"delete_file": `Delete a file.

Use this tool to:
- Remove temporary files
- Clean up unused code
- Delete test artifacts

Important:
- This is a destructive operation
- Cannot be undone
- Use with caution`,

	"copy_file": `Copy a file to a new location.

Use this tool to:
- Create backups
- Duplicate templates
- Copy configuration files

Important:
- Source file must exist
- Destination will be overwritten if exists`,

	"move_file": `Move or rename a file.

Use this tool to:
- Rename files
- Reorganize project structure
- Move files between directories

Important:
- Source file must exist
- Atomic operation (rename)`,

	"explain": `Explain code or a concept.

Use this tool to:
- Understand complex code
- Get explanations of algorithms
- Learn about design patterns
- Clarify technical concepts

Important:
- Returns detailed explanation
- Use when you need to understand something`,

	"summarize": `Summarize content.

Use this tool to:
- Summarize long documents
- Create code summaries
- Generate brief overviews
- Extract key points

Important:
- Returns concise summary
- Use for long content`,

	"test_generate": `Generate tests for code.

Use this tool to:
- Create unit tests
- Generate test cases
- Improve test coverage
- Automate test creation

Important:
- Generates test code
- Use for files without tests`,

	"diff_compare": `Compare two files and show differences.

Use this tool to:
- Compare file versions
- Find changes between files
- Review modifications
- Understand differences

Important:
- Shows line-by-line differences
- Uses +/- format like git diff`,

	"format_code": `Format code files.

Use this tool to:
- Format Go code (gofmt)
- Format TypeScript/JavaScript (prettier)
- Format Python (black)
- Standardize code style

Important:
- Modifies files in place
- Uses language-specific formatters`,

	"lint_check": `Run linter on code files.

Use this tool to:
- Check code quality
- Find potential issues
- Enforce code standards
- Detect common mistakes

Important:
- Returns lint warnings/errors
- Use before committing code`,

	"dependency_analyze": `Analyze project dependencies.

Use this tool to:
- List project dependencies
- Check dependency versions
- Find outdated packages
- Understand project structure

Important:
- Supports Go, Node.js, Python
- Returns dependency tree`,

	// Agent 编排工具
	"agent_spawn": `Spawn a new agent to handle a task.

Use this tool to:
- Create a new agent with a specific task
- Assign a label for identification
- Specify model and max turns
- Run tasks in parallel

Important:
- Each agent runs independently
- Use label to track agent progress
- Can specify different models`,

	"agent_send_message": `Send a message to an agent.

Use this tool to:
- Send instructions to a running agent
- Provide additional context
- Update task requirements
- Request status updates

Important:
- Agent must be running
- Message is delivered immediately`,

	"agent_list": `List all active agents.

Use this tool to:
- See running agents
- Check agent status
- Get agent IDs for communication
- Monitor parallel execution

Important:
- Returns agent IDs and labels
- Shows current status`,

	"agent_status": `Get agent status and progress.

Use this tool to:
- Check agent execution progress
- See turn count and tool calls
- Monitor agent health
- Get completion status

Important:
- Returns detailed status
- Shows turn and tool counts`,

	"agent_abort": `Abort a running agent.

Use this tool to:
- Stop a running agent
- Cancel long-running tasks
- Free up resources
- Handle stuck agents

Important:
- Agent stops immediately
- No partial results saved`,

	// MCP 工具
	"mcp_list_servers": `List configured MCP servers.

Use this tool to:
- See available MCP servers
- Check server status
- Get server capabilities
- Discover available tools

Important:
- Returns server list
- Shows enabled/disabled status`,

	"mcp_list_tools": `List tools from an MCP server.

Use this tool to:
- Discover available tools
- See tool parameters
- Understand tool capabilities
- Plan tool usage

Important:
- Requires server name
- Returns tool definitions`,

	"mcp_call_tool": `Call a tool on an MCP server.

Use this tool to:
- Execute MCP server tools
- Pass arguments to tools
- Get tool results
- Integrate external tools

Important:
- Requires server and tool name
- Arguments as JSON object`,

	"mcp_list_resources": `List resources from an MCP server.

Use this tool to:
- Discover available resources
- See resource types
- Access external data
- Integrate with MCP servers

Important:
- Requires server name
- Returns resource list`,

	"mcp_read_resource": `Read a resource from an MCP server.

Use this tool to:
- Access MCP server resources
- Read external data
- Get resource content
- Integrate with MCP servers

Important:
- Requires server and resource URI
- Returns resource content`,

	// 任务管理工具
	"task_create": `Create a new task.

Use this tool to:
- Track work items
- Set task priorities
- Assign responsibilities
- Plan project work

Important:
- Returns task ID
- Can set active form for progress display
- Visible output redacts raw task text`,

	"task_get": `Get task details.

Use this tool to:
- Check task status
- See task description
- View task progress
- Get task metadata

Important:
- Requires task ID
- Returns full task details`,

	"task_list": `List all tasks.

Use this tool to:
- See all work items
- Check task status
- Filter by status
- Monitor progress

Important:
- Returns task list
- Shows status and owner`,

	"task_update": `Update a task.

Use this tool to:
- Change task status
- Update description
- Assign owner
- Track progress

Important:
- Requires task ID
- Can update multiple fields
- Visible output redacts raw task text`,

	// Lint 工具
	"lint": `Run linter on code files.

Use this tool to:
- Check code quality
- Find potential issues
- Enforce code standards
- Detect common mistakes

Important:
- Supports Go, TypeScript, Python
- Returns lint warnings/errors
- Use before committing code`,

	// 智能代码编辑工具
	"code_complete": `Intelligent code completion.

Use this tool to:
- Get code completion suggestions
- Analyze context for completions
- Support multiple languages
- Provide smart suggestions

Important:
- Analyzes file context
- Returns completion items
- Supports position-based completion`,

	"code_generate": `Generate code from description.

Use this tool to:
- Generate functions, classes, modules
- Generate test cases
- Generate documentation
- Support multiple languages

Important:
- Requires description and language
- Returns generated code
- Can write to file`,

	"refactor": `Get refactoring suggestions.

Use this tool to:
- Analyze code structure
- Identify refactoring opportunities
- Provide refactoring suggestions
- Support safe refactoring

Important:
- Analyzes code complexity
- Returns refactoring suggestions
- Supports multiple refactoring types`,

	// 自动 Git 工作流工具
	"git_auto_commit": `Automatic git commit with smart message generation.

Use this tool to:
- Auto-generate commit messages
- Analyze changes for commit
- Support selective file commit
- Auto-push after commit

Important:
- Analyzes code changes
- Generates meaningful commit messages
- Supports auto-push`,

	"git_analyze_change": `Analyze git changes.

Use this tool to:
- Analyze file changes
- Count additions/deletions
- Identify change types
- Provide change suggestions

Important:
- Returns detailed change analysis
- Supports selective file analysis
- Provides change summary`,

	"git_smart_push": `Smart git push with conflict detection.

Use this tool to:
- Push with conflict detection
- Support force push
- Auto-resolve simple conflicts
- Provide push suggestions

Important:
- Detects conflicts before push
- Supports multiple remotes
- Provides push status`,

	"git_smart_pull": `Smart git pull with rebase support.

Use this tool to:
- Pull with rebase support
- Auto-resolve conflicts
- Support multiple remotes
- Provide pull suggestions

Important:
- Supports rebase mode
- Auto-resolves simple conflicts
- Provides pull status`,

	"git_conflict_resolver": `Resolve git conflicts.

Use this tool to:
- Resolve merge conflicts
- Support multiple strategies
- Auto-resolve when possible
- Provide resolution suggestions

Important:
- Supports ours/theirs strategies
- Auto-resolves when possible
- Provides resolution status`,

	// 测试优化工具
	"test_coverage": `Analyze test coverage.

Use this tool to:
- Analyze code coverage
- Find uncovered code
- Generate coverage report
- Track coverage trends

Important:
- Returns detailed coverage
- Supports multiple languages
- Provides coverage suggestions`,

	"test_smart_generate": `Smart test generation.

Use this tool to:
- Generate tests from function signatures
- Generate boundary tests
- Generate error handling tests
- Support multiple test types

Important:
- Analyzes code structure
- Generates comprehensive tests
- Supports multiple languages`,

	"test_run": `Run tests with smart detection.

Use this tool to:
- Run tests automatically
- Detect test framework
- Collect test results
- Generate test reports

Important:
- Supports multiple frameworks
- Returns detailed results
- Provides test status`,

	"test_report": `Generate test reports.

Use this tool to:
- Generate test reports
- Support multiple formats
- Include coverage data
- Track test trends

Important:
- Supports text, JSON, HTML
- Includes detailed metrics
- Provides test summary`,

	"test_quality": `Evaluate test quality.

Use this tool to:
- Evaluate test quality
- Score test coverage
- Provide improvement suggestions
- Track quality trends

Important:
- Returns quality score
- Provides suggestions
- Supports multiple metrics`,

	// 安全扫描工具
	"secret_scan": `Scan for hardcoded secrets.

Use this tool to:
- Detect API keys, tokens, passwords
- Find hardcoded credentials
- Scan environment variables
- Check configuration files

Important:
- Detects multiple secret patterns
- Returns detailed findings
- Provides fix suggestions`,

	"sql_injection": `Detect SQL injection vulnerabilities.

Use this tool to:
- Detect string concatenation SQL
- Find unparameterized queries
- Check dynamic SQL building
- Analyze query construction

Important:
- Analyzes code patterns
- Returns vulnerability details
- Provides fix suggestions`,

	"xss_detection": `Detect XSS vulnerabilities.

Use this tool to:
- Detect innerHTML usage
- Find eval() usage
- Check output escaping
- Analyze input sanitization

Important:
- Analyzes output patterns
- Returns vulnerability details
- Provides fix suggestions`,

	"path_traversal": `Detect path traversal vulnerabilities.

Use this tool to:
- Detect path concatenation
- Find unvalidated paths
- Check file access patterns
- Analyze path handling

Important:
- Analyzes path patterns
- Returns vulnerability details
- Provides fix suggestions`,

	"command_injection": `Detect command injection vulnerabilities.

Use this tool to:
- Detect command concatenation
- Find unparameterized commands
- Check shell execution
- Analyze command construction

Important:
- Analyzes command patterns
- Returns vulnerability details
- Provides fix suggestions`,

	// 依赖漏洞检测工具
	"dependency_vuln": `Detect dependency vulnerabilities.

Use this tool to:
- Scan dependency files
- Check known vulnerabilities
- Find outdated packages
- Provide upgrade suggestions

Important:
- Supports multiple package managers
- Returns vulnerability details
- Provides fix versions`,

	// 安全报告和修复工具
	"security_report": `Generate security scan report.

Use this tool to:
- Generate security reports
- Support multiple formats
- Include vulnerability details
- Provide fix suggestions

Important:
- Supports text, JSON, HTML
- Includes detailed metrics
- Provides recommendations`,

	"security_fix": `Get security fix suggestions.

Use this tool to:
- Get fix suggestions
- Provide code examples
- Show before/after code
- Explain fix rationale

Important:
- Returns fix suggestions
- Provides code examples
- Supports multiple languages`,

	// 错误处理工具
	"error_handler": `Handle errors with user-friendly messages.

Use this tool to:
- Convert errors to friendly messages
- Provide error suggestions
- Show error context
- Support error codes

Important:
- Returns user-friendly messages
- Provides fix suggestions
- Supports error codes`,

	"error_list": `List all error codes.

Use this tool to:
- List all error codes
- Show error categories
- Provide error descriptions
- Support error search

Important:
- Returns error code list
- Shows error categories
- Provides descriptions`,

	"error_search": `Search error codes.

Use this tool to:
- Search error codes
- Find error descriptions
- Get error suggestions
- Support keyword search

Important:
- Returns matching errors
- Shows error details
- Provides suggestions`,

	// 工作流工具
	"workflow_run": `Run a workflow template.

Use this tool to:
- Run predefined workflows
- Execute multiple steps
- Automate common tasks
- Support custom args

Important:
- Requires template name
- Executes all steps
- Returns execution result`,

	"workflow_list": `List all workflow templates.

Use this tool to:
- List available workflows
- Show workflow descriptions
- Display step counts
- Show workflow tags

Important:
- Returns workflow list
- Shows descriptions
- Provides tags`,

	"workflow_search": `Search workflow templates.

Use this tool to:
- Search workflows by keyword
- Find matching workflows
- Show workflow details
- Support tag search

Important:
- Returns matching workflows
- Shows descriptions
- Provides tags`,

	"workflow_info": `Get workflow template info.

Use this tool to:
- Get workflow details
- Show workflow steps
- Display workflow tags
- Show workflow description

Important:
- Returns workflow details
- Shows all steps
- Provides description`,

	// 工具推荐
	"tool_recommend": `Get tool recommendations for a task.

Use this tool to:
- Get tool suggestions
- Find appropriate tools
- Understand tool usage
- Plan task execution

Important:
- Requires task description
- Returns tool recommendations
- Provides usage reasons
- Visible output redacts the raw task description`,

	// 批量文件操作
	"batch_rename": `Batch rename files.

Use this tool to:
- Rename multiple files
- Use pattern matching
- Support regex patterns

Important:
- Requires file list
- Supports pattern matching
- Returns rename results`,

	"batch_replace": `Batch replace text in files.

Use this tool to:
- Replace text in multiple files
- Support regex patterns
- Preview changes

Important:
- Requires file list
- Supports regex
- Returns replace results`,

	"batch_delete": `Batch delete files.

Use this tool to:
- Delete multiple files
- Require confirmation
- Support wildcards

Important:
- Requires file list
- Requires confirmation
- Returns delete results`,

	"batch_copy": `Batch copy files.

Use this tool to:
- Copy multiple files
- Support directories
- Preserve permissions

Important:
- Requires file list
- Requires destination
- Returns copy results`,

	"batch_move": `Batch move files.

Use this tool to:
- Move multiple files
- Support directories
- Preserve permissions

Important:
- Requires file list
- Requires destination
- Returns move results`,

	// 智能格式化
	"format_json": `Format JSON content.

Use this tool to:
- Format JSON strings
- Pretty print JSON
- Validate JSON

Important:
- Requires JSON content
- Returns formatted JSON
- Supports indentation`,

	"format_table": `Format data as table.

Use this tool to:
- Format data as table
- Support custom headers
- Align columns

Important:
- Requires data array
- Returns formatted table
- Supports headers`,

	"format_code_v2": `Format code content.

Use this tool to:
- Format code strings
- Support multiple languages
- Clean up code

Important:
- Requires code content
- Returns formatted code
- Supports languages`,

	"format_markdown": `Format Markdown content.

Use this tool to:
- Format Markdown strings
- Clean up formatting
- Normalize whitespace

Important:
- Requires Markdown content
- Returns formatted Markdown`,

	// 语法高亮
	"syntax_highlight": `Highlight code syntax.

Use this tool to:
- Highlight code syntax
- Support multiple languages
- Support themes

Important:
- Requires code content
- Returns highlighted code
- Supports themes`,

	// 结果过滤
	"filter_output": `Filter output by type.

Use this tool to:
- Filter by error/warning/info
- Filter by keyword
- Extract specific lines

Important:
- Requires content
- Supports filter types
- Returns filtered content`,

	"filter_json": `Filter JSON by path.

Use this tool to:
- Extract JSON values
- Support dot notation
- Navigate JSON structure

Important:
- Requires JSON content
- Supports path notation
- Returns filtered value`,

	"filter_lines": `Filter lines by pattern.

Use this tool to:
- Filter lines by pattern
- Support regex
- Invert filter

Important:
- Requires content
- Supports patterns
- Returns filtered lines`,

	// 输出导出
	"export_to_file": `Export content to file.

Use this tool to:
- Export to file
- Support multiple formats
- Create directories

Important:
- Requires content
- Requires file path
- Returns export status`,

	"export_to_json": `Export data to JSON.

Use this tool to:
- Export to JSON
- Pretty print
- Validate data

Important:
- Requires data
- Returns JSON string
- Supports formatting`,

	"export_to_markdown": `Export to Markdown.

Use this tool to:
- Export to Markdown
- Support sections
- Include metadata

Important:
- Requires title and content
- Returns Markdown string
- Supports sections`,

	"export_to_html": `Export to HTML.

Use this tool to:
- Export to HTML
- Support styles
- Include metadata

Important:
- Requires title and content
- Returns HTML string
- Supports styles`,

	// 工具组合
	"tool_combo": `Execute tool combinations for complex tasks.

Use this tool to:
- Execute multiple tools in sequence
- Automate common workflows
- Combine tools for complex tasks

Supported combinations:
- code review (lint + security + test coverage)
- test generation (analysis + generation + run + coverage)
- commit code (status + analyze + lint + commit + push)
- code generation (generate + format + lint + test)
- refactoring (analysis + suggest + coverage + lint + test)
- security scan (secrets + SQL + XSS + path + command + dependency)
- dependency management (analyze + vulnerability + report)
- documentation (analysis + explain + summarize + export)

Important:
- Requires task description
- Returns tool combination
- Supports auto-execution
- Visible output redacts the raw task description`,
}

// GetToolDescription 获取工具的详细描述
func GetToolDescription(name string) string {
	if desc, ok := ToolDescriptions[name]; ok {
		return desc
	}
	return ""
}
