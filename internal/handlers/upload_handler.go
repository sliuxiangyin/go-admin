package handlers

import (
	"github.com/gofiber/fiber/v3"
	"go-vite-tailwind-admin/internal/infra/response"
	"go-vite-tailwind-admin/internal/services"
)

type UploadHandler struct {
	*AdminBase
	uploadService *services.UploadService
}

func NewUploadHandler(router fiber.Router, uploadService *services.UploadService) *UploadHandler {
	h := &UploadHandler{
		uploadService: uploadService,
	}
	router.Post("/image", h.Image).Name(".image")
	router.Delete("/delete/:path", h.Delete).Name(".delete")
	return h
}

func (ctr *UploadHandler) Image(ctx fiber.Ctx) error {
	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		return response.Error(ctx, "上传文件不存在", nil)
	}
	uploadType := ctx.Query("type", "default")
	uploadPrefix := ctr.Config(ctx).Server.BackendAddress

	path, err := ctr.uploadService.SaveImage(fileHeader, uploadPrefix, uploadType)
	if err != nil {
		return response.Error(ctx, "上传失败", err)
	}

	return response.Ok(ctx, "ok", fiber.Map{
		"value": path,
	})
}

func (ctr *UploadHandler) Delete(ctx fiber.Ctx) error {
	path := ctx.Params("path")
	err := ctr.uploadService.Delete(path)
	if err != nil {
		return response.Error(ctx, "删除失败", err)
	}
	return response.Ok(ctx, "ok", fiber.Map{
		"status": 0,
		"msg":    "删除成功",
	})
}
