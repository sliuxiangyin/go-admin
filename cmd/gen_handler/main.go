package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

type TemplateData struct {
	Name      string
	NameLower string
	NameCase  string
}

func main() {
	if len(os.Args) < 3 {
		// 更新使用说明：现在第一个参数是handler输出路径
		fmt.Println("Usage: go run main.go gen <HandlerOutputPath> [RouteFilePath] [--force]")
		return
	}

	// 原name参数改为从handler文件路径自动提取
	handlerOut := os.Args[2]                            // 第一个参数是handler输出路径（如internal/handlers/home_handler.go）
	baseName := filepath.Base(handlerOut)               // 获取文件名：home_handler.go
	name := strings.TrimSuffix(baseName, "_handler.go") // 提取name：home
	// 验证name是否成功提取
	if name == baseName {
		panic("handler文件名必须包含'_handler.go'后缀（如home_handler.go）")
	}

	// 剩余参数处理（路由路径和--force标志）
	routePath := "admin.go" // 默认路由路径
	force := false
	for _, arg := range os.Args[3:] {
		if arg == "--force" {
			force = true
		} else if strings.HasSuffix(arg, ".go") {
			routePath = arg
		}
	}

	data := TemplateData{
		Name:     toCamelCase(name),
		NameCase: SnakeToCamel(name),
	}
	fmt.Printf("name : %s ,NameCase: %s \n", data.Name, data.NameCase)

	serviceOut := strings.Replace(handlerOut, "handlers", "services", 1)
	serviceOut = strings.Replace(serviceOut, "_handler", "_service", 1)

	check(generateFile("templates/handler.tmpl", handlerOut, data, force))
	check(generateFile("templates/service.tmpl", serviceOut, data, force))
	check(injectRoute(routePath, data))

	fmt.Println("✅ Done.")
}

func generateFile(tmplPath, outputPath string, data TemplateData, force bool) error {
	if _, err := os.Stat(outputPath); err == nil && !force {
		fmt.Printf("Skip: %s already exists. Use --force to overwrite.\n", outputPath)
		return nil
	}
	fmt.Printf("Generating %s ...\n", outputPath)

	tmplContent, err := os.ReadFile(tmplPath)
	if err != nil {
		return err
	}
	tmpl, err := template.New("tmpl").Parse(string(tmplContent))
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return err
	}

	os.MkdirAll(filepath.Dir(outputPath), os.ModePerm)
	return os.WriteFile(outputPath, buf.Bytes(), 0644)
}

func injectRoute(routePath string, data TemplateData) error {
	content, err := os.ReadFile(routePath)
	if err != nil {
		return err
	}
	code := string(content)

	startMarker := "// --- auto:register:start ---"
	endMarker := "// --- auto:register:end ---"

	startIdx := strings.Index(code, startMarker)
	endIdx := strings.Index(code, endMarker)
	if startIdx == -1 || endIdx == -1 || startIdx > endIdx {
		return fmt.Errorf("cannot find route markers")
	}

	// 提取现有注册代码区域（起始标记后到结束标记前）
	existingCode := code[startIdx+len(startMarker) : endIdx]

	// 生成新的注册代码
	newLine := fmt.Sprintf(`	handlers.New%sHandler(adminRoute.Group("/%s"), services.New%sService())`,
		data.Name, data.NameCase, data.Name)

	// 检查是否已存在相同代码（避免重复）
	if !strings.Contains(existingCode, newLine) {
		// 追加新代码到现有代码末尾（保留原有缩进）
		existingCode += "\n" + newLine
	}

	// 重新组合完整代码
	newCode := code[:startIdx+len(startMarker)] + existingCode + "\n" + code[endIdx:]
	return os.WriteFile(routePath, []byte(newCode), 0644)
}

func toCamelCase(str string) string {
	parts := strings.Split(str, "_")
	var result string
	for _, part := range parts {
		if part == "" { // 跳过空片段（处理连续下划线）
			continue
		}
		result += strings.Title(part) // 每个单词首字母大写
	}
	return result
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

// SnakeToCamel 将蛇形命名转换为驼峰命名
// 例如：created_at → createdAt, user_name → userName
func SnakeToCamel(s string) string {
	words := strings.Split(s, "_")
	println(s)
	println(words)
	for i := 1; i < len(words); i++ {
		// 将每个单词首字母大写（除了第一个单词）
		words[i] = strings.Title(words[i])
	}
	return strings.Join(words, "")
}
