package services

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"
)

type UploadService struct{}

func NewUploadService() *UploadService {
	return &UploadService{}
}

// SaveImage 保存上传的图片
func (s *UploadService) SaveImage(file *multipart.FileHeader, uploadPrefix string, uploadType string) (string, error) {
	saveDir := filepath.Join("uploads", uploadPrefix, uploadType)
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		return "", err
	}

	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	savePath := filepath.Join(saveDir, filename)

	if err := saveFile(file, savePath); err != nil {
		return "", err
	}

	// 返回相对路径（用于 delete）
	return savePath, nil
}

// Delete 删除图片
func (s *UploadService) Delete(path string) error {
	// 安全校验: 禁止删除上层目录
	if path == "" || filepath.IsAbs(path) || filepath.Clean(path) != path {
		return fmt.Errorf("非法路径")
	}
	return os.Remove(path)
}

// 辅助函数
func saveFile(file *multipart.FileHeader, dst string) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer func() {
		if cerr := src.Close(); cerr != nil {
			fmt.Printf("warning: failed to close source file: %v\n", cerr)
		}
	}()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := out.Close(); cerr != nil {
			fmt.Printf("warning: failed to close destination file: %v\n", cerr)
		}
	}()

	_, err = io.Copy(out, src)
	return err
}
