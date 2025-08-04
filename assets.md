# 实现开发和生产环境分离的静态文件处理方案

以下是实现开发时直接读取文件系统、生产环境使用 `//go:embed` 的完整解决方案：

## 1. 使用构建标签分离实现

### 创建两个版本的文件

`static_prod.go` (生产环境使用 embed)
```go
//go:build prod

package main

import (
	"embed"
	"go-vite-tailwind-admin/internal"
)

//go:embed dist/*
var staticFiles embed.FS

func main() {
	internal.Boot(staticFiles)
}
```

`static_dev.go` (开发环境使用 os.DirFS)
```go
//go:build !prod

package main

import (
	"go-vite-tailwind-admin/internal"
	"os"
)

func main() {
	// 开发时直接使用本地文件系统
	staticFiles := os.DirFS("dist")
	internal.Boot(staticFiles)
}
```

## 2. 使用环境变量控制

`main.go` (统一入口)
```go
package main

import (
	"embed"
	"go-vite-tailwind-admin/internal"
	"io/fs"
	"log"
	"os"
)

//go:embed dist/*
var embeddedFiles embed.FS

func main() {
	var staticFS fs.FS
	var err error

	if os.Getenv("APP_ENV") == "production" {
		// 生产环境使用嵌入文件
		staticFS, err = fs.Sub(embeddedFiles, "dist")
		if err != nil {
			log.Fatal("Failed to create sub filesystem:", err)
		}
	} else {
		// 开发环境使用本地文件系统
		staticFS = os.DirFS("dist")
	}

	internal.Boot(staticFS)
}
```

## 3. 使用接口抽象文件系统

### 3.1 定义文件系统接口

`internal/filesystem/interface.go`
```go
package filesystem

import "io/fs"

type FileSystem interface {
	fs.FS
	ReadFile(name string) ([]byte, error)
}
```

### 3.2 实现生产环境版本

`internal/filesystem/embedded.go`
```go
//go:build prod

package filesystem

import (
	"embed"
	"io/fs"
)

type embeddedFS struct {
	fs embed.FS
}

func New() FileSystem {
	//go:embed dist/*
	var staticFiles embed.FS
	return &embeddedFS{staticFiles}
}

func (e *embeddedFS) Open(name string) (fs.File, error) {
	return e.fs.Open("dist/" + name)
}

func (e *embeddedFS) ReadFile(name string) ([]byte, error) {
	return e.fs.ReadFile("dist/" + name)
}
```

### 3.3 实现开发环境版本

`internal/filesystem/local.go`
```go
//go:build !prod

package filesystem

import (
	"io/fs"
	"os"
)

type localFS struct {
	root string
}

func New() FileSystem {
	return &localFS{"dist"}
}

func (l *localFS) Open(name string) (fs.File, error) {
	return os.DirFS(l.root).Open(name)
}

func (l *localFS) ReadFile(name string) ([]byte, error) {
	return os.ReadFile(l.root + "/" + name)
}
```

### 3.4 在 main 中使用

`main.go`
```go
package main

import "go-vite-tailwind-admin/internal/filesystem"

func main() {
	fs := filesystem.New()
	internal.Boot(fs)
}
```

## 4. 构建和运行命令

### 开发模式
```bash
# 直接运行（使用本地文件系统）
go run .

# 或者明确设置环境变量
APP_ENV=development go run .
```

### 生产构建
```bash
# 使用构建标签
go build -tags prod -o app

# 或使用环境变量
APP_ENV=production go build -o app
```

## 5. 热重载配置（开发环境）

`.air.toml` 配置确保监听文件变化：
```toml
[build]
cmd = "go build -o ./tmp/main ."
bin = "./tmp/main"
include_ext = ["go", "html", "css", "js"]
exclude_dir = ["dist"]  # 开发时不监听dist，因为直接读取文件系统
```

## 6. 最佳实践建议

1. **开发体验优化**：
    - 使用 `air` 实现热重载
    - 配置前端开发服务器代理（Vite）

2. **生产优化**：
   ```bash
   # 生产构建命令示例
   CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags prod -ldflags="-w -s" -o app
   ```

3. **目录结构**：
   ```
   project/
   ├── dist/                # 前端构建输出
   ├── internal/
   │   ├── filesystem/      # 文件系统抽象
   │   └── ...             # 其他内部包
   ├── static_prod.go      # 生产实现
   ├── static_dev.go       # 开发实现
   └── main.go             # 主入口
   ```

这种架构提供了：
- 开发时：即时文件修改生效，无需重新构建
- 生产环境：所有资源嵌入二进制，部署简单
- 清晰的关注点分离
- 易于测试和维护