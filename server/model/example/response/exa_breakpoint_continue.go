package response

import "github.com/flipped-aurora/gin-vue-admin/server/model/example"

type FilePathResponse struct {
	FilePath string `json:"filePath"` // 合并完成后的文件存储路径
}

type FileResponse struct {
	File example.ExaFile `json:"file"` // 断点续传文件及已上传切片信息
}
