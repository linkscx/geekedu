package service

import (
	"common/logger"
	"context"
	"encoding/json"
	"errors"
	"logicserver/model"
	"logicserver/mq"
	"logicserver/mq/events"
	"os"
	"strconv"
	"time"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
	"github.com/google/uuid"
)

// OSSService 处理与对象存储服务相关的操作
type OSSService struct{}

// NewOSSService 创建新的OSSService实例
func NewOSSService() *OSSService {
	return &OSSService{}
}

// InitUpload 生成简单上传的预签名URL
func (s *OSSService) InitUpload(
	courseID int32, objectName string, contentType string,
) (string, error) {
	// 从环境变量获取OSS配置
	region := os.Getenv("OSS_REGION")
	bucketName := os.Getenv("OSS_BUCKET_NAME")
	accessKeyID := os.Getenv("OSS_ACCESS_KEY_ID")
	accessKeySecret := os.Getenv("OSS_ACCESS_KEY_SECRET")
	if region == "" || bucketName == "" || accessKeyID == "" || accessKeySecret == "" {
		logger.Errorln("OSS配置未正确读取(.env.local)")
		return "", errors.New("OSS配置未正确读取(.env.local)")
	}

	cfg := oss.LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewEnvironmentVariableCredentialsProvider()).
		WithRegion(region)

	client := oss.NewClient(cfg)

	// 生成PutObject的预签名URL，显式指定Content-Type
	// 匹配前端可能发送的默认Content-Type
	result, err := client.Presign(context.TODO(), &oss.PutObjectRequest{
		Bucket:      oss.Ptr(bucketName),
		Key:         oss.Ptr(objectName),
		ContentType: oss.Ptr(contentType),
	},
		oss.PresignExpires(10*time.Minute),
	)
	if err != nil {
		logger.Debugf("生成上传预签名URL失败: %v", err)
		return "", err
	}
	return result.URL, nil
}

// InitMultipartUpload 生成分片预签名URL以便上传文件
func (s *OSSService) InitMultipartUpload(
	courseID int32, objectName string, fileSize int64, contentType string,
) (string, error) {
	// 从环境变量获取OSS配置, ACCESS_KEY_ID, ACCESS_KEY_SECRET会在credentials中获取
	region := os.Getenv("OSS_REGION")
	bucketName := os.Getenv("OSS_BUCKET_NAME")
	accessKeyID := os.Getenv("OSS_ACCESS_KEY_ID")
	accessKeySecret := os.Getenv("OSS_ACCESS_KEY_SECRET")
	partSize, err := strconv.ParseInt(os.Getenv("OSS_UPLOAD_PARTSIZE"), 10, 64)
	if region == "" || bucketName == "" || accessKeyID == "" ||
		accessKeySecret == "" || partSize <= 0 || err != nil {
		logger.Errorln("OSS配置未正确读取(.env.local)")
		return "", errors.New("OSS配置未正确读取(.env.local)")
	}
	totalParts := int((fileSize + partSize - 1) / partSize)

	logger.Debugf("Content-Type: %s", contentType)

	cfg := oss.LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewEnvironmentVariableCredentialsProvider()).
		WithRegion(region)

	client := oss.NewClient(cfg)

	// 初始化分片上传
	resp, err := client.InitiateMultipartUpload(context.TODO(), &oss.InitiateMultipartUploadRequest{
		Bucket:      oss.Ptr(bucketName),
		Key:         oss.Ptr(objectName),
		ContentType: oss.Ptr(contentType),
	})
	if err != nil {
		logger.Debugf("初始化分片上传失败: %v", err)
		return "", err
	}
	uploadId := resp.UploadId
	logger.Debugf("Upload ID: %s", *uploadId)
	logger.Debugf("Total parts: %d", totalParts)

	// 生成每个分片的预签名URL
	expire := time.Hour // 预签名 URL 的有效期设置为 1 小时
	var parts []model.SignedPart
	for i := 1; i <= totalParts; i++ {
		req := &oss.UploadPartRequest{
			Bucket:     oss.Ptr(bucketName),
			Key:        oss.Ptr(objectName),
			PartNumber: int32(i),
			UploadId:   uploadId,
		}
		presignResult, err := client.Presign(context.TODO(), req, oss.PresignExpiration(time.Now().Add(expire)))
		if err != nil {
			logger.Debugf("生成分片 %d 的预签名URL失败: %v", i, err)
			return "", err
		}

		parts = append(parts, model.SignedPart{
			PartNumber: i,
			URL:        presignResult.URL,
			Method:     "PUT",
		})
	}

	// 输出 JSON
	out := model.UploadInitResponse{
		UploadId: *uploadId,
		Parts:    parts,
	}
	outJSON, _ := json.MarshalIndent(out, "", "  ")
	return string(outJSON), nil
}

// CompleteMultipartUpload 完成分片上传
func (s *OSSService) CompleteMultipartUpload(
	courseID int32, objectName string, uploadId string,
) error {
	// 从环境变量获取OSS配置
	region := os.Getenv("OSS_REGION")
	bucketName := os.Getenv("OSS_BUCKET_NAME")
	accessKeyID := os.Getenv("OSS_ACCESS_KEY_ID")
	accessKeySecret := os.Getenv("OSS_ACCESS_KEY_SECRET")
	if region == "" || bucketName == "" || accessKeyID == "" || accessKeySecret == "" {
		logger.Errorln("OSS配置未正确读取(.env.local)")
		return errors.New("OSS配置未正确读取(.env.local)")
	}

	cfg := oss.LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewEnvironmentVariableCredentialsProvider()).
		WithRegion(region)

	client := oss.NewClient(cfg)

	// 列举已上传分片，构建完整分片列表
	partListResp, err := client.ListParts(context.TODO(), &oss.ListPartsRequest{
		Bucket:   oss.Ptr(bucketName),
		Key:      oss.Ptr(objectName),
		UploadId: oss.Ptr(uploadId),
	})
	if err != nil {
		logger.Debugf("列举已上传分片失败: %v", err)
		return err
	}

	var parts []oss.UploadPart
	for _, p := range partListResp.Parts {
		parts = append(parts, oss.UploadPart{
			PartNumber: p.PartNumber,
			ETag:       p.ETag,
		})
	}

	// 合并已上传的分片
	completeResult, err := client.CompleteMultipartUpload(context.TODO(), &oss.CompleteMultipartUploadRequest{
		Bucket:   oss.Ptr(bucketName),
		Key:      oss.Ptr(objectName),
		UploadId: oss.Ptr(uploadId),
		CompleteMultipartUpload: &oss.CompleteMultipartUpload{
			Parts: parts,
		},
	})
	if err != nil {
		logger.Debugf("合并分片失败: %v", err)
		return err
	}

	// 打印合并结果
	logger.Debugln("上传完成, 合并结果:")
	logger.Debugf("Bucket:   %s\n", oss.ToString(completeResult.Bucket))
	logger.Debugf("Key:      %s\n", oss.ToString(completeResult.Key))
	logger.Debugf("ETag:     %s\n", oss.ToString(completeResult.ETag))
	logger.Debugf("Status:   %s\n", completeResult.Status)

	// 发布视频上传事件（异步）
	go func() {
		producer := mq.NewProducer()
		event := events.VideoUploadedEvent{
			EventID:    uuid.New().String(),
			CourseID:   courseID,
			ObjectName: objectName,
			UploadID:   uploadId,
			FileSize:   0, // 可以从 OSS 获取文件大小，这里暂时设为 0
			UploadedAt: time.Now(),
		}
		err := producer.PublishVideoUploaded(context.Background(), event)
		if err != nil {
			logger.Errorf("发布视频上传事件失败: %v", err)
		} else {
			logger.Infof("视频上传事件已发布: course_id=%d, object_name=%s", courseID, objectName)
		}
	}()

	return nil
}

// GetPresignedUrls 获取预签名URL列表
func (s *OSSService) GetPresignedUrls(
	objectNames []string, duration time.Duration) ([]string, error) {
	if len(objectNames) == 0 {
		logger.Debugln("objectName列表为空")
		return []string{}, errors.New("objectName列表为空")
	}

	logger.Debugf("objectNames: %v", objectNames)

	// 从环境变量获取OSS配置
	region := os.Getenv("OSS_REGION")
	bucketName := os.Getenv("OSS_BUCKET_NAME")
	accessKeyID := os.Getenv("OSS_ACCESS_KEY_ID")
	accessKeySecret := os.Getenv("OSS_ACCESS_KEY_SECRET")
	if region == "" || bucketName == "" || accessKeyID == "" || accessKeySecret == "" {
		logger.Errorln("OSS配置未正确读取(.env.local)")
		return nil, errors.New("OSS配置未正确读取(.env.local)")
	}

	// 加载默认配置并设置凭证提供者和区域
	cfg := oss.LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewEnvironmentVariableCredentialsProvider()).
		WithRegion(region)

	// 创建OSS客户端
	client := oss.NewClient(cfg)

	// 生成GetObject的预签名URL
	var urls []string
	for _, objectName := range objectNames {
		result, err := client.Presign(context.TODO(), &oss.GetObjectRequest{
			Bucket: oss.Ptr(bucketName),
			Key:    oss.Ptr(objectName),
		},
			oss.PresignExpires(duration),
		)
		if err != nil {
			logger.Debugf("生成预签名URL失败, file:%v, err:%v", objectName, err)
			continue
		}
		urls = append(urls, result.URL)
	}

	return urls, nil
}
