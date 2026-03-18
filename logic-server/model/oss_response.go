package model

// SignedPart 表示每个分片的预签名URL信息
type SignedPart struct {
	PartNumber int    `json:"part_number"`
	URL        string `json:"url"`
	Method     string `json:"method"`
}

// UploadInitResponse 包含初始化分片上传的响应信息
type UploadInitResponse struct {
	UploadId string       `json:"upload_id"`
	Parts    []SignedPart `json:"parts"`
}
