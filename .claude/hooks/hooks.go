package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode"
)

// HookInput 输入数据结构
type HookInput struct {
	SessionID      string      `json:"session_id"`
	TranscriptPath string      `json:"transcript_path"`
	CWD            string      `json:"cwd"`
	PermissionMode string      `json:"permission_mode"`
	Prompt         string      `json:"prompt"`
	ToolName       string      `json:"tool_name,omitempty"`
	ToolInput      interface{} `json:"tool_input,omitempty"`
}

// 全局配置结构
type GlobalConfig struct {
	Version      string                 `json:"version"`
	Description  string                 `json:"description"`
	ProjectTypes map[string]ProjectType `json:"projectTypes"`
	Linters      map[string]Linter      `json:"linters"`
	Commands     map[string]Command     `json:"commands"`
	Reminders    map[string]Reminder    `json:"reminders"`
	Features     Features               `json:"features"`
	SkillRules   *SkillRules            `json:"skillRules,omitempty"`
}

// 功能开关配置
type Features struct {
	SessionTracking bool `json:"sessionTracking"`
	TypeScriptCheck bool `json:"typeScriptCheck"`
	FileAnalysis    bool `json:"fileAnalysis"`
	GitIntegration  bool `json:"gitIntegration"`
	ErrorCaching    bool `json:"errorCaching"`
	MultiRepo       bool `json:"multiRepo"`
	ContentAnalysis bool `json:"contentAnalysis"`
	BuildAnalysis   bool `json:"buildAnalysis"`
	SkillActivation bool `json:"skillActivation"`
}

// 项目类型定义
type ProjectType struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Detection   Detection  `json:"detection"`
	Hooks       HookConfig `json:"hooks"`
}

type Detection struct {
	Files    []string `json:"files"`
	Patterns []string `json:"patterns"`
	Keywords []string `json:"keywords"`
	Exclude  []string `json:"exclude"`
}

type HookConfig struct {
	UserPromptSubmit []HookAction `json:"UserPromptSubmit"`
	PostToolUse      []HookAction `json:"PostToolUse"`
	Stop             []HookAction `json:"Stop"`
}

type HookAction struct {
	Type      string                 `json:"type"`
	Name      string                 `json:"name"`
	Enabled   bool                   `json:"enabled"`
	Condition map[string]interface{} `json:"condition,omitempty"`
	Config    map[string]interface{} `json:"config,omitempty"`
}

// Linter 配置
type Linter struct {
	Name     string   `json:"name"`
	Patterns []string `json:"patterns"`
	Rules    []Rule   `json:"rules"`
}

type Rule struct {
	Name    string `json:"name"`
	Pattern string `json:"pattern"`
	Type    string `json:"type"`
	Message string `json:"message"`
}

// Command 配置
type Command struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Type        string    `json:"type,omitempty"`
	ConfigFile  string    `json:"configFile,omitempty"`
	Commands    []CmdStep `json:"commands,omitempty"`
	APIPatterns []string  `json:"apiPatterns,omitempty"`
	Message     string    `json:"message,omitempty"`
}

type CmdStep struct {
	Name          string   `json:"name"`
	Command       string   `json:"command"`
	Args          []string `json:"args"`
	IgnoreError   bool     `json:"ignoreError"`
	SkipIfMissing bool     `json:"skipIfMissing"`
}

// Reminder 配置
type Reminder struct {
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	Message  string    `json:"message,omitempty"`
	Sections []Section `json:"sections,omitempty"`
}

type Section struct {
	Title string   `json:"title"`
	Items []string `json:"items"`
}

// 会话跟踪器（可选功能）
type SessionTracker struct {
	SessionID       string            `json:"session_id"`
	ProjectDir      string            `json:"project_dir"`
	CacheDir        string            `json:"cache_dir"`
	EditedFiles     []EditedFile      `json:"edited_files"`
	AffectedRepos   map[string]bool   `json:"affected_repos"`
	TSCErrors       map[string]string `json:"tsc_errors"`
	BuildErrors     []BuildError      `json:"build_errors"`
	AnalysisResults map[string]string `json:"analysis_results"`
	StartTime       time.Time         `json:"start_time"`
}

type EditedFile struct {
	Path      string    `json:"path"`
	Tool      string    `json:"tool"`
	Timestamp time.Time `json:"timestamp"`
	Repo      string    `json:"repo"`
	Category  string    `json:"category"`
}

type BuildError struct {
	Repo      string    `json:"repo"`
	Count     int       `json:"count"`
	Details   string    `json:"details"`
	Timestamp time.Time `json:"timestamp"`
}

// TypeScript 检测器（可选功能）
type TSCChecker struct {
	ProjectDir  string
	CacheDir    string
	RepoConfigs map[string]TSConfig
}

type TSConfig struct {
	ConfigPath string
	ProjectDir string
	Command    string
}

// 文件分析器（可选功能）
type FileAnalyzer struct {
	Patterns map[string]AnalysisPattern
}

type AnalysisPattern struct {
	Name       string `json:"name"`
	Pattern    string `json:"pattern"`
	Category   string `json:"category"`
	Suggestion string `json:"suggestion"`
}

// Git 检测器（可选功能）
type GitDetector struct {
	ServiceDirs []string
	ProjectDir  string
}

var (
	configFile = flag.String("config", "config.json", "Config file path")
	hookType   = flag.String("type", "", "Hook type: UserPromptSubmit, PostToolUse, Stop")
	debug      = flag.Bool("debug", false, "Enable debug mode")
)

var globalConfig GlobalConfig
var currentSession *SessionTracker

func main() {
	flag.Parse()

	if *hookType == "" {
		fmt.Fprintf(os.Stderr, "Usage: %s -type=<hook_type> [-config=<config_file>] [-debug]\n", os.Args[0])
		os.Exit(1)
	}

	// 读取配置
	if err := loadConfig(); err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// 读取输入数据
	input, err := readInput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	// 初始化会话跟踪（如果启用）
	if globalConfig.Features.SessionTracking {
		initSessionTracking(input)
	}

	// 执行对应的hook
	switch *hookType {
	case "UserPromptSubmit":
		executeUserPromptSubmit(input)
	case "PostToolUse":
		executePostToolUse(input)
	case "Stop":
		executeStop(input)
	default:
		fmt.Fprintf(os.Stderr, "Unknown hook type: %s\n", *hookType)
		os.Exit(1)
	}
}

func loadConfig() error {
	// 获取可执行文件所在目录
	execPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("getting executable path: %w", err)
	}
	execDir := filepath.Dir(execPath)

	// 在可执行文件所在目录查找 config.json
	configPath := filepath.Join(execDir, *configFile)
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("reading config file: %w", err)
	}

	// 设置默认功能配置
	var config struct {
		Version      string                 `json:"version"`
		Description  string                 `json:"description"`
		ProjectTypes map[string]ProjectType `json:"projectTypes"`
		Linters      map[string]Linter      `json:"linters"`
		Commands     map[string]Command     `json:"commands"`
		Reminders    map[string]Reminder    `json:"reminders"`
		Features     *Features              `json:"features"`
		SkillRules   *SkillRules            `json:"skillRules,omitempty"`
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("parsing config: %w", err)
	}

	// 如果没有features配置，使用默认值
	if config.Features == nil {
		config.Features = &Features{
			SessionTracking: false,
			TypeScriptCheck: false,
			FileAnalysis:    false,
			GitIntegration:  false,
			ErrorCaching:    false,
			MultiRepo:       false,
			ContentAnalysis: false,
			BuildAnalysis:   false,
		}
	}

	globalConfig = GlobalConfig{
		Version:      config.Version,
		Description:  config.Description,
		ProjectTypes: config.ProjectTypes,
		Linters:      config.Linters,
		Commands:     config.Commands,
		Reminders:    config.Reminders,
		Features:     *config.Features,
		SkillRules:   config.SkillRules,
	}

	return nil
}

func readInput() (*HookInput, error) {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return nil, fmt.Errorf("reading stdin: %w", err)
	}

	var input HookInput
	if len(data) > 0 {
		if err := json.Unmarshal(data, &input); err != nil {
			return nil, fmt.Errorf("parsing input JSON: %w", err)
		}
	}

	// 设置默认值
	if input.CWD == "" {
		if wd, err := os.Getwd(); err == nil {
			input.CWD = wd
		}
	}

	return &input, nil
}

func initSessionTracking(input *HookInput) {
	if !globalConfig.Features.SessionTracking {
		return
	}

	// 获取项目目录
	projectDir := input.CWD
	if projectDir == "" {
		if wd, err := os.Getwd(); err == nil {
			projectDir = wd
		}
	}

	// 创建缓存目录
	cacheDir := filepath.Join(projectDir, ".cache", "hooks")
	os.MkdirAll(cacheDir, 0755)

	// 初始化会话跟踪器
	currentSession = &SessionTracker{
		SessionID:       input.SessionID,
		ProjectDir:      projectDir,
		CacheDir:        cacheDir,
		EditedFiles:     make([]EditedFile, 0),
		AffectedRepos:   make(map[string]bool),
		TSCErrors:       make(map[string]string),
		AnalysisResults: make(map[string]string),
		StartTime:       time.Now(),
	}
}

// executeShellCommand 跨平台执行shell命令
func executeShellCommand(cmdStr string, dir string) ([]byte, error) {
	// Windows下使用cmd，Unix系统使用sh
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", cmdStr)
	} else {
		cmd = exec.Command("sh", "-c", cmdStr)
	}

	cmd.Dir = dir
	return cmd.CombinedOutput()
}

func detectProjectType(projectDir string) string {
	for typeKey, ptype := range globalConfig.ProjectTypes {
		detected := true

		// 检查文件存在
		if len(ptype.Detection.Files) > 0 {
			found := false
			for _, file := range ptype.Detection.Files {
				if _, err := os.Stat(filepath.Join(projectDir, file)); err == nil {
					found = true
					break
				}
			}
			if !found {
				detected = false
			}
		}

		// 检查模式匹配
		if detected && len(ptype.Detection.Patterns) > 0 {
			found := false
			for _, pattern := range ptype.Detection.Patterns {
				// 使用跨平台文件搜索
				if searchInFiles(projectDir, pattern) {
					found = true
					break
				}
			}
			if !found {
				detected = false
			}
		}

		// 检查排除模式
		if detected && len(ptype.Detection.Exclude) > 0 {
			for _, exclude := range ptype.Detection.Exclude {
				// 使用跨平台文件搜索
				if searchInFiles(projectDir, exclude) {
					detected = false
					break
				}
			}
		}

		if detected {
			if *debug {
				fmt.Fprintf(os.Stderr, "Detected project type: %s\n", ptype.Name)
			}
			return typeKey
		}
	}

	return "unknown"
}

func executeUserPromptSubmit(input *HookInput) {
	// 技能激活
	if input.Prompt != "" {
		activateSkills(input.Prompt)
	}

	projectType := detectProjectType(input.CWD)
	ptype, exists := globalConfig.ProjectTypes[projectType]
	if !exists {
		return
	}

	for _, action := range ptype.Hooks.UserPromptSubmit {
		// 如果有enabled字段且为false，跳过
		if action.Enabled == false {
			continue
		}
		executeAction(action, input)
	}
}

func executePostToolUse(input *HookInput) {
	projectType := detectProjectType(input.CWD)
	ptype, exists := globalConfig.ProjectTypes[projectType]
	if !exists {
		return
	}

	// 记录编辑的文件（如果启用会话跟踪）
	if globalConfig.Features.SessionTracking && currentSession != nil && input.ToolName != "" {
		if toolInput, ok := input.ToolInput.(map[string]interface{}); ok {
			if filePath, ok := toolInput["file_path"].(string); ok {
				currentSession.EditedFiles = append(currentSession.EditedFiles, EditedFile{
					Path:      filePath,
					Tool:      input.ToolName,
					Timestamp: time.Now(),
					Category:  detectFileCategory(filePath),
				})

				// 文件内容分析（如果启用）
				if globalConfig.Features.ContentAnalysis {
					analyzeFile(filePath)
				}
			}
		}
	}

	for _, action := range ptype.Hooks.PostToolUse {
		// 如果有enabled字段且为false，跳过
		if action.Enabled == false {
			continue
		}

		// 检查条件
		if action.Condition != nil {
			if !checkCondition(action.Condition, input) {
				continue
			}
		}

		executeAction(action, input)
	}

	// 保存会话数据
	if globalConfig.Features.SessionTracking && currentSession != nil {
		saveSession()
	}
}

func executeStop(input *HookInput) {
	projectType := detectProjectType(input.CWD)
	ptype, exists := globalConfig.ProjectTypes[projectType]
	if !exists {
		return
	}

	for _, action := range ptype.Hooks.Stop {
		// 如果有enabled字段且为false，跳过
		if action.Enabled == false {
			continue
		}
		executeAction(action, input)
	}

	// 错误解析流程（如果启用）
	if globalConfig.Features.ErrorCaching && currentSession != nil {
		runErrorResolutionFlow()
	}
}

func executeAction(action HookAction, input *HookInput) {
	switch action.Type {
	case "linter":
		executeLinter(action.Name, input)
	case "command":
		executeCommand(action.Name, input)
	case "reminder":
		executeReminder(action.Name, input)
	case "conditional":
		// 条件动作在executePostToolUse中已经处理
	default:
		if *debug {
			fmt.Fprintf(os.Stderr, "Unknown action type: %s\n", action.Type)
		}
	}
}

func executeLinter(name string, input *HookInput) {
	linter, exists := globalConfig.Linters[name]
	if !exists {
		return
	}

	// 获取文件路径
	var filePath string
	if input.ToolName != "" {
		if toolInput, ok := input.ToolInput.(map[string]interface{}); ok {
			if path, ok := toolInput["file_path"].(string); ok {
				filePath = path
			}
		}
	}

	if filePath == "" {
		return
	}

	// 检查文件是否匹配linter模式
	matched := false
	for _, pattern := range linter.Patterns {
		if match, _ := filepath.Match(pattern, filepath.Base(filePath)); match {
			matched = true
			break
		}
	}

	if !matched {
		return
	}

	// 读取文件内容
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	lines := strings.Split(string(content), "\n")

	// 应用规则
	for _, rule := range linter.Rules {
		regex, err := regexp.Compile(rule.Pattern)
		if err != nil {
			continue
		}

		for i, line := range lines {
			if regex.MatchString(line) {
				switch rule.Type {
				case "simplePattern":
					fmt.Printf("⚠️  %s\n", rule.Message)
				case "commentCheck":
					if !strings.HasPrefix(strings.TrimSpace(line), "//") {
						fmt.Printf("⚠️  %d: %s\n", i+1, rule.Message)
					}
				case "errorHandling":
					if !strings.Contains(line, "if") && !strings.Contains(line, "check") {
						fmt.Printf("⚠️  %d: %s\n", i+1, rule.Message)
					}
				case "contextUsage":
					if !strings.Contains(line, "ctx") {
						fmt.Printf("⚠️  %d: %s\n", i+1, rule.Message)
					}
				default:
					fmt.Printf("⚠️  %d: %s\n", i+1, rule.Message)
				}
			}
		}
	}
}

func executeCommand(name string, input *HookInput) {
	cmd, exists := globalConfig.Commands[name]
	if !exists {
		return
	}

	switch cmd.Type {
	case "apiDoc":
		executeAPIDocCheck(cmd, input)
	default:
		executeGenericCommand(cmd, input)
	}
}

func executeAPIDocCheck(cmd Command, input *HookInput) {
	var filePath string
	if input.ToolName != "" {
		if toolInput, ok := input.ToolInput.(map[string]interface{}); ok {
			if path, ok := toolInput["file_path"].(string); ok {
				filePath = path
			}
		}
	}

	if filePath == "" {
		return
	}

	// 检查文件路径是否匹配API模式
	for _, pattern := range cmd.APIPatterns {
		if match, _ := filepath.Match(pattern, filePath); match {
			fmt.Printf("📝 %s\n", cmd.Message)
			break
		}
	}
}

func executeGenericCommand(cmd Command, input *HookInput) {
	// 如果指定了配置文件，使用文件中的检查
	if cmd.ConfigFile != "" {
		executeConfigFileCommand(cmd.ConfigFile, input)
		return
	}

	// 执行预定义命令
	for _, step := range cmd.Commands {
		// 跳过缺失的命令
		if step.SkipIfMissing {
			if _, err := exec.LookPath(step.Command); err != nil {
				continue
			}
		}

		// 构建命令参数
		args := make([]string, len(step.Args))
		copy(args, step.Args)

		// 替换占位符
		for i, arg := range args {
			if input.ToolName != "" {
				if toolInput, ok := input.ToolInput.(map[string]interface{}); ok {
					if filePath, ok := toolInput["file_path"].(string); ok {
						arg = strings.ReplaceAll(arg, "{file}", filePath)
					}
				}
			}
			args[i] = arg
		}

		// 执行命令
		cmdExec := exec.Command(step.Command, args...)
		cmdExec.Dir = input.CWD
		output, err := cmdExec.CombinedOutput()

		if err != nil && !step.IgnoreError {
			fmt.Printf("❌ %s failed: %v\n", step.Name, err)
			if len(output) > 0 {
				fmt.Printf("Output: %s\n", string(output))
			}
		} else if *debug {
			fmt.Printf("✅ %s completed\n", step.Name)
		}
	}
}

func executeConfigFileCommand(configFile string, input *HookInput) {
	// 读取检查配置
	data, err := os.ReadFile(configFile)
	if err != nil {
		return
	}

	var checks struct {
		Checks []Check `json:"checks"`
	}
	if err := json.Unmarshal(data, &checks); err != nil {
		return
	}

	// 获取文件路径
	var filePath string
	if input.ToolName != "" {
		if toolInput, ok := input.ToolInput.(map[string]interface{}); ok {
			if path, ok := toolInput["file_path"].(string); ok {
				filePath = path
			}
		}
	}

	for _, check := range checks.Checks {
		if matchPattern(check.File, filePath) {
			// 执行检查
			for _, cmdStr := range check.Commands {
				output, err := executeShellCommand(cmdStr, input.CWD)
				if err != nil {
					fmt.Printf("❌ Check failed: %s\n", check.Name)
					if len(output) > 0 {
						fmt.Printf("Output: %s\n", string(output))
					}
				}
			}
		}
	}
}

type Check struct {
	Name     string   `json:"name"`
	File     string   `json:"file"`
	Commands []string `json:"commands"`
}

func executeReminder(name string, input *HookInput) {
	reminder, exists := globalConfig.Reminders[name]
	if !exists {
		return
	}

	switch reminder.Type {
	case "simple":
		fmt.Printf("💡 %s\n", reminder.Message)
	case "structured":
		fmt.Printf("\n📋 %s\n", reminder.Name)
		for _, section := range reminder.Sections {
			fmt.Printf("\n📌 %s:\n", section.Title)
			for _, item := range section.Items {
				fmt.Printf("  • %s\n", item)
			}
		}
	}
}

func checkCondition(condition map[string]interface{}, input *HookInput) bool {
	// 检查路径模式
	if pathPattern, ok := condition["pathPattern"].(string); ok {
		if input.ToolName != "" {
			if toolInput, ok := input.ToolInput.(map[string]interface{}); ok {
				if filePath, ok := toolInput["file_path"].(string); ok {
					if match, _ := filepath.Match(pathPattern, filePath); !match {
						return false
					}
				}
			}
		}
	}

	return true
}

func detectFileCategory(filePath string) string {
	ext := filepath.Ext(filePath)
	switch ext {
	case ".go":
		return "go"
	case ".js", ".jsx":
		return "javascript"
	case ".ts", ".tsx":
		return "typescript"
	case ".py":
		return "python"
	case ".rs":
		return "rust"
	case ".vue":
		return "vue"
	case ".java":
		return "java"
	case ".cpp", ".c":
		return "cpp"
	default:
		return "other"
	}
}

func analyzeFile(filePath string) {
	if !globalConfig.Features.ContentAnalysis {
		return
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	// 定义分析模式
	patterns := map[string]AnalysisPattern{
		"try-catch": {
			Name:       "try-catch",
			Pattern:    `(?i)\btry\s*\{`,
			Category:   "error-handling",
			Suggestion: "Good error handling detected",
		},
		"async-await": {
			Name:       "async-await",
			Pattern:    `\basync\s+\w+.*\bawait\b`,
			Category:   "async",
			Suggestion: "Async/await pattern detected",
		},
		"TODO": {
			Name:       "TODO",
			Pattern:    `(?i)\bTODO\b`,
			Category:   "todo",
			Suggestion: "TODO item found",
		},
		"FIMXE": {
			Name:       "FIXME",
			Pattern:    `(?i)\bFIXME\b`,
			Category:   "fixme",
			Suggestion: "FIXME item found",
		},
		"password": {
			Name:       "password",
			Pattern:    `(?i)(password|pwd|secret)\s*[=:]\s*["\'][^"\']+["\']`,
			Category:   "security",
			Suggestion: "Hardcoded password detected",
		},
	}

	// 分析文件内容
	for name, pattern := range patterns {
		regex, err := regexp.Compile(pattern.Pattern)
		if err != nil {
			continue
		}

		if regex.Match(content) {
			if currentSession != nil {
				currentSession.AnalysisResults[filePath+":"+name] = pattern.Suggestion
			}

			if pattern.Category == "security" {
				fmt.Printf("🔒 %s: %s\n", filePath, pattern.Suggestion)
			}
		}
	}
}

func saveSession() {
	if currentSession == nil {
		return
	}

	data, err := json.MarshalIndent(currentSession, "", "  ")
	if err != nil {
		return
	}

	sessionFile := filepath.Join(currentSession.CacheDir, "session.json")
	os.WriteFile(sessionFile, data, 0644)
}

func runErrorResolutionFlow() {
	if currentSession == nil {
		return
	}

	fmt.Fprintf(os.Stderr, "\n🚨 Errors detected during this session\n")
	fmt.Fprintf(os.Stderr, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")

	// 显示 TypeScript 错误
	if len(currentSession.TSCErrors) > 0 {
		fmt.Fprintf(os.Stderr, "\n📋 TypeScript Errors:\n")
		for _, errors := range currentSession.TSCErrors {
			fmt.Fprintf(os.Stderr, "%s\n", errors)
		}
	}

	// 显示构建错误
	if len(currentSession.BuildErrors) > 0 {
		fmt.Fprintf(os.Stderr, "\n🔨 Build Errors:\n")
		for _, err := range currentSession.BuildErrors {
			fmt.Fprintf(os.Stderr, "Repository: %s\n", err.Repo)
			fmt.Fprintf(os.Stderr, "%s\n", err.Details)
		}
	}

	// 显示分析结果
	if len(currentSession.AnalysisResults) > 0 {
		fmt.Fprintf(os.Stderr, "\n📊 File Analysis Results:\n")
		for file, result := range currentSession.AnalysisResults {
			fmt.Fprintf(os.Stderr, "• %s: %s\n", file, result)
		}
	}
}

func matchPattern(pattern, path string) bool {
	if pattern == "" || path == "" {
		return false
	}

	// 支持通配符匹配
	matched, _ := filepath.Match(pattern, filepath.Base(path))
	return matched
}

// searchInFiles 在目录中搜索包含指定模式的文件（跨平台）
func searchInFiles(dir, pattern string) bool {
	regex, err := regexp.Compile(pattern)
	if err != nil {
		// 如果正则表达式编译失败，尝试字符串匹配
		return searchStringInFiles(dir, pattern)
	}

	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 忽略错误继续搜索
		}

		// 跳过一些目录
		if info.IsDir() {
			basename := filepath.Base(path)
			if basename == ".git" || basename == "node_modules" ||
				basename == ".cache" || basename == ".vscode" ||
				strings.HasPrefix(basename, ".") {
				return filepath.SkipDir
			}
			return nil
		}

		// 只搜索文本文件
		ext := strings.ToLower(filepath.Ext(path))
		if !isTextFile(ext) {
			return nil
		}

		// 读取文件内容
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		// 搜索模式
		if regex.Match(data) {
			return errors.New("found") // 提前终止搜索
		}

		return nil
	}) != nil
}

// searchStringInFiles 在目录中搜索包含指定字符串的文件
func searchStringInFiles(dir, pattern string) bool {
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if info.IsDir() {
			basename := filepath.Base(path)
			if basename == ".git" || basename == "node_modules" ||
				basename == ".cache" || basename == ".vscode" ||
				strings.HasPrefix(basename, ".") {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if !isTextFile(ext) {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		if strings.Contains(string(data), pattern) {
			return errors.New("found")
		}

		return nil
	}) != nil
}

// isTextFile 判断是否为文本文件
func isTextFile(ext string) bool {
	textExts := map[string]bool{
		".go":    true,
		".js":    true,
		".ts":    true,
		".java":  true,
		".py":    true,
		".rs":    true,
		".cpp":   true,
		".c":     true,
		".h":     true,
		".hpp":   true,
		".kt":    true,
		".scala": true,
		".rb":    true,
		".php":   true,
		".cs":    true,
		".html":  true,
		".css":   true,
		".xml":   true,
		".json":  true,
		".yaml":  true,
		".yml":   true,
		".toml":  true,
		".md":    true,
		".txt":   true,
		".sql":   true,
		".sh":    true,
		".bat":   true,
		".ps1":   true,
		".vue":   true,
		".jsx":   true,
		".tsx":   true,
	}
	return textExts[ext]
}

// 技能激活相关结构体
type PromptTriggers struct {
	Keywords          []string `json:"keywords,omitempty"`
	IntentPatterns    []string `json:"intentPatterns,omitempty"`
	FilePatterns      []string `json:"filePatterns,omitempty"`
	ContextKeywords   []string `json:"contextKeywords,omitempty"`
	ExcludeKeywords   []string `json:"excludeKeywords,omitempty"`
}

type SkillRule struct {
	Type              string          `json:"type"`        // guardrail, domain
	Enforcement       string          `json:"enforcement"` // block, suggest, warn
	Priority          string          `json:"priority"`    // critical, high, medium, low
	Description       string          `json:"description,omitempty"`
	PromptTriggers    *PromptTriggers `json:"promptTriggers,omitempty"`
	Weight            int            `json:"weight,omitempty"`            // 权重，用于排序
	Category          string         `json:"category,omitempty"`          // 分类
	Tags              []string       `json:"tags,omitempty"`              // 标签
	RelatedSkills     []string       `json:"relatedSkills,omitempty"`     // 相关技能
}

type SkillRules struct {
	Version     string               `json:"version"`
	Description string               `json:"description"`
	Skills      map[string]SkillRule `json:"skills"`
}

type MatchedSkill struct {
	Name         string    `json:"name"`
	MatchType    string    `json:"matchType"`    // keyword, intent, file, context
	Config       SkillRule `json:"config"`
	Score        float64   `json:"score"`         // 匹配分数
	MatchedText  string    `json:"matchedText"`   // 匹配到的文本
	Reason       string    `json:"reason"`        // 匹配原因
}

// 技能激活函数
func activateSkills(prompt string) {
	if !globalConfig.Features.SkillActivation || globalConfig.SkillRules == nil {
		return
	}

	// 预处理提示词
	processedPrompt := preprocessPrompt(prompt)
	var matchedSkills []MatchedSkill

	// 检查每个技能
	for skillName, config := range globalConfig.SkillRules.Skills {
		if config.PromptTriggers == nil {
			continue
		}

		// 检查排除关键词
		if shouldExcludeSkill(processedPrompt, config.PromptTriggers.ExcludeKeywords) {
			continue
		}

		// 多维度匹配并计算分数
		if match := evaluateSkillMatch(processedPrompt, skillName, config); match.Score > 0 {
			matchedSkills = append(matchedSkills, match)
		}
	}

	// 去重和排序
	matchedSkills = deduplicateAndSort(matchedSkills)

	// 输出匹配的技能
	if len(matchedSkills) > 0 {
		displaySkillSuggestions(matchedSkills)
	}
}

// preprocessPrompt 预处理提示词
func preprocessPrompt(prompt string) string {
	// 转换为小写
	lower := strings.ToLower(prompt)

	// 移除多余的空格
	lower = regexp.MustCompile(`\s+`).ReplaceAllString(lower, " ")

	// 移除标点符号（保留中文标点）
	lower = strings.Map(func(r rune) rune {
		if unicode.IsPunct(r) && r < 128 {
			return ' '
		}
		return r
	}, lower)

	// 再次清理空格
	lower = regexp.MustCompile(`\s+`).ReplaceAllString(strings.TrimSpace(lower), " ")

	return lower
}

// shouldExcludeSkill 检查是否应该排除该技能
func shouldExcludeSkill(prompt string, excludeKeywords []string) bool {
	if excludeKeywords == nil {
		return false
	}

	for _, keyword := range excludeKeywords {
		if strings.Contains(prompt, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
}

// evaluateSkillMatch 评估技能匹配度
func evaluateSkillMatch(prompt, skillName string, config SkillRule) MatchedSkill {
	var match MatchedSkill
	match.Name = skillName
	match.Config = config

	// 1. 关键词匹配（权重：0.4）
	if keywordScore, matchedText := matchKeywords(prompt, config.PromptTriggers.Keywords); keywordScore > 0 {
		match.Score += keywordScore * 0.4
		match.MatchedText = matchedText
		match.MatchType = "keyword"
		match.Reason = fmt.Sprintf("关键词匹配: %s", matchedText)
	}

	// 2. 意图模式匹配（权重：0.5）
	if intentScore, matchedText := matchIntentPatterns(prompt, config.PromptTriggers.IntentPatterns); intentScore > 0 {
		match.Score += intentScore * 0.5
		if match.Score == 0 { // 第一次匹配
			match.MatchedText = matchedText
			match.MatchType = "intent"
			match.Reason = fmt.Sprintf("意图匹配: %s", matchedText)
		}
	}

	// 3. 上下文关键词匹配（权重：0.3）
	if contextScore, matchedText := matchContextKeywords(prompt, config.PromptTriggers.ContextKeywords); contextScore > 0 {
		match.Score += contextScore * 0.3
		if match.Score == 0 {
			match.MatchedText = matchedText
			match.MatchType = "context"
			match.Reason = fmt.Sprintf("上下文匹配: %s", matchedText)
		}
	}

	// 4. 应用权重
	if config.Weight > 0 {
		match.Score *= float64(config.Weight) / 100.0
	}

	return match
}

// matchKeywords 匹配关键词
func matchKeywords(prompt string, keywords []string) (float64, string) {
	if keywords == nil {
		return 0, ""
	}

	maxScore := 0.0
	var bestMatch string

	for _, keyword := range keywords {
		lowerKeyword := strings.ToLower(keyword)

		// 完全匹配
		if prompt == lowerKeyword {
			return 1.0, keyword
		}

		// 包含匹配
		if strings.Contains(prompt, lowerKeyword) {
			score := float64(len(lowerKeyword)) / float64(len(prompt))
			if score > maxScore {
				maxScore = score
				bestMatch = keyword
			}
		}

		// 词语匹配（分词后）
		words := strings.Fields(prompt)
		for _, word := range words {
			if word == lowerKeyword {
				score := 0.8
				if score > maxScore {
					maxScore = score
					bestMatch = keyword
				}
			}
		}
	}

	return maxScore, bestMatch
}

// matchIntentPatterns 匹配意图模式
func matchIntentPatterns(prompt string, patterns []string) (float64, string) {
	if patterns == nil {
		return 0, ""
	}

	maxScore := 0.0
	var bestMatch string

	for _, pattern := range patterns {
		// 构建正则表达式
		regexPattern := "(?i)" + pattern
		if regex, err := regexp.Compile(regexPattern); err == nil {
			if matches := regex.FindStringSubmatch(prompt); len(matches) > 0 {
				// 根据匹配的长度计算分数
				score := float64(len(matches[0])) / float64(len(prompt))
				if score > maxScore {
					maxScore = score
					bestMatch = pattern
				}
			}
		}
	}

	return maxScore, bestMatch
}

// matchContextKeywords 匹配上下文关键词
func matchContextKeywords(prompt string, keywords []string) (float64, string) {
	if keywords == nil {
		return 0, ""
	}

	count := 0
	var matchedKeywords []string

	for _, keyword := range keywords {
		if strings.Contains(prompt, strings.ToLower(keyword)) {
			count++
			matchedKeywords = append(matchedKeywords, keyword)
		}
	}

	if count == 0 {
		return 0, ""
	}

	// 上下文匹配分数基于匹配的关键词数量
	score := float64(count) / float64(len(keywords))
	return score * 0.6, strings.Join(matchedKeywords, ", ")
}

// deduplicateAndSort 去重并排序匹配的技能
func deduplicateAndSort(skills []MatchedSkill) []MatchedSkill {
	// 去重（同一技能只保留最高分数的）
	uniqueSkills := make(map[string]MatchedSkill)
	for _, skill := range skills {
		if existing, ok := uniqueSkills[skill.Name]; ok {
			if skill.Score > existing.Score {
				uniqueSkills[skill.Name] = skill
			}
		} else {
			uniqueSkills[skill.Name] = skill
		}
	}

	// 转换为切片
	result := make([]MatchedSkill, 0, len(uniqueSkills))
	for _, skill := range uniqueSkills {
		result = append(result, skill)
	}

	// 按分数排序
	sort.Slice(result, func(i, j int) bool {
		// 优先级排序
		priorityOrder := map[string]int{
			"critical": 4,
			"high":     3,
			"medium":   2,
			"low":      1,
		}

		p1 := priorityOrder[result[i].Config.Priority]
		p2 := priorityOrder[result[j].Config.Priority]

		if p1 != p2 {
			return p1 > p2
		}

		// 分数排序
		return result[i].Score > result[j].Score
	})

	return result
}

func displaySkillSuggestions(skills []MatchedSkill) {
	output := "\n"
	output += "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n"
	output += "🎯 开发技能激活建议\n"
	output += "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n"

	// 显示前3个最相关的技能
	maxShow := 3
	if len(skills) < maxShow {
		maxShow = len(skills)
	}

	output += "🔍 最匹配的技能:\n"
	for i := 0; i < maxShow; i++ {
		s := skills[i]
		output += fmt.Sprintf("\n%d. %s\n", i+1, s.Name)

		// 匹配分数和原因
		output += fmt.Sprintf("   匹配度: %.0f%%\n", s.Score*100)
		output += fmt.Sprintf("   匹配方式: %s\n", getMatchTypeDisplayName(s.MatchType))
		output += fmt.Sprintf("   原因: %s\n", s.Reason)

		// 技能描述
		if s.Config.Description != "" {
			output += fmt.Sprintf("   📝 %s\n", s.Config.Description)
		}

		// 标签
		if len(s.Config.Tags) > 0 {
			output += fmt.Sprintf("   🏷️ %s\n", strings.Join(s.Config.Tags, ", "))
		}

		// 优先级
		output += fmt.Sprintf("   ⭐ 优先级: %s\n", getPriorityDisplayName(s.Config.Priority))
	}

	// 显示其他相关技能
	if len(skills) > maxShow {
		output += fmt.Sprintf("\n📋 其他相关技能 (%d个):\n", len(skills)-maxShow)
		for i := maxShow; i < len(skills); i++ {
			s := skills[i]
			output += fmt.Sprintf("   • %s (%.0f%%)", s.Name, s.Score*100)
			if s.Config.Description != "" {
				output += fmt.Sprintf(" - %s", s.Config.Description)
			}
			output += "\n"
		}
	}

	// 相关技能建议
	if relatedSkills := getRelatedSkills(skills[0:maxShow]); len(relatedSkills) > 0 {
		output += "\n🔗 相关技能建议:\n"
		for _, skill := range relatedSkills {
			output += fmt.Sprintf("   • %s\n", skill)
		}
	}

	output += "\n💡 使用方法:\n"
	output += "   Skill: <技能名>  # 激活对应技能获取详细指导\n"
	output += "\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n"

	fmt.Print(output)
}

// getMatchTypeDisplayName 获取匹配类型的显示名称
func getMatchTypeDisplayName(matchType string) string {
	displayNames := map[string]string{
		"keyword": "关键词匹配",
		"intent":  "意图识别",
		"context": "上下文匹配",
		"file":    "文件类型匹配",
	}

	if name, ok := displayNames[matchType]; ok {
		return name
	}
	return matchType
}

// getPriorityDisplayName 获取优先级的显示名称
func getPriorityDisplayName(priority string) string {
	displayNames := map[string]string{
		"critical": "关键",
		"high":     "高",
		"medium":   "中",
		"low":      "低",
	}

	if name, ok := displayNames[priority]; ok {
		return name
	}
	return priority
}

// getRelatedSkills 获取相关技能
func getRelatedSkills(skills []MatchedSkill) []string {
	var relatedSkills []string
	skillSet := make(map[string]bool)

	// 收集所有相关技能
	for _, skill := range skills {
		if skill.Config.RelatedSkills != nil {
			for _, related := range skill.Config.RelatedSkills {
				// 避免重复和已经在列表中的技能
				if !skillSet[related] {
					isInList := false
					for _, s := range skills {
						if s.Name == related {
							isInList = true
							break
						}
					}
					if !isInList {
						relatedSkills = append(relatedSkills, related)
						skillSet[related] = true
					}
				}
			}
		}
	}

	return relatedSkills
}
