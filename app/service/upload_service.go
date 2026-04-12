package service

import (
	"context"
	"fmt"
	"mime/multipart"

	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/core"
)

// UploadService 上传服务
type UploadService struct {
	client *core.CozeAPIClient
}

// NewUploadService 创建上传服务
func NewUploadService(client *core.CozeAPIClient) *UploadService {
	return &UploadService{client: client}
}

// type UploadFileOpenRequest struct {
// 	// file type
// 	ContentType string `thrift:"ContentType,1,required" header:"Content-Type,required" json:"ContentType,required"`
// 	// binary data
// 	Data []byte `thrift:"Data,2,required" json:"Data,required" raw_body:",required"`
// 	Base *Base  `thrift:"Base,255" form:"Base" json:"Base" query:"Base"`
// }

// ========== Coze 后台提供的API并不支持这个请求访问，根据CURL测试出了一版自定义API以供使用 ==========

// // UploadFileOpenRequest 上传文件请求体
// type UploadFileOpenRequest struct {
// 	ContentType string `json:"Content-Type"` // 文件类型
// 	Data        []byte `json:"Data"`         // 二进制数据
// }

type UploadFileOpenFixRequest struct {
	File        multipart.File // 文件流
	FileName    string         // 文件名
	ContentType string         // 文件类型
}

type File struct {
	ID        string `json:"id,omitempty"`
	Bytes     int64  `json:"bytes,omitempty"`      // bytes
	CreatedAt int64  `json:"created_at,omitempty"` // create at
	FileName  string `json:"file_name,omitempty"`  // file name
	URL       string `json:"URL,omitempty"`
	URI       string `json:"URI,omitempty"` // 仅openapi场景有用。白名单用户会返回文件url
}

type UploadFileOpenResponse struct {
	File     File     `json:"data,omitempty"`
	Code     int64    `json:"code,required"`
	Msg      string   `json:"msg,required"`
	BaseResp BaseResp `json:"BaseResp"`
}

// UploadFileOpenResponse 上传文件响应体
// type UploadFileOpenResponse struct {
// 	Data *File `json:"data,omitempty"`
// }

// UploadFileOpen .
// func (us *UploadService) UploadFileOpen(ctx context.Context, req *UploadFileOpenRequest) (*UploadFileOpenResponse, error) {
// 	var resp UploadFileOpenResponse
//
// 	// 发起请求
// 	_, err := us.client.Client.R().
// 		SetContext(ctx).
// 		SetBody(req.Data).
// 		SetAuthToken(us.client.APIKey).
// 		SetBody(req).
// 		SetResult(&resp).
// 		Post(us.client.BaseURL + "/v1/files/upload")
// 	if err != nil {
// 		return nil, fmt.Errorf("upload file failed: %w", err)
// 	}
// 	log.Println(resp.File.CreatedAt)
// 	return &resp, nil
// }

func (us *UploadService) UploadFileOpenFix(ctx context.Context, req *UploadFileOpenFixRequest) (*UploadFileOpenResponse, error) {
	var resp UploadFileOpenResponse

	// 发起请求
	_, err := us.client.Client.R().
		SetContext(ctx).
		SetAuthToken(us.client.APIKey).
		SetFileReader("file", req.FileName, req.File). // 表单文件字段
		SetHeader("Content-Type", "multipart/form-data").
		SetResult(&resp).
		Post(us.client.BaseURL + "/v1/files/upload")
	if err != nil {
		return nil, fmt.Errorf("upload file failed: %w", err)
	}
	return &resp, nil
}
