package client

import (
	"common/logger"
	"context"
	course_pb "proto/course"
	"time"
	"webserver/dto"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

// CourseClient 课程客户端
type CourseClient struct {
	grpcClient course_pb.CourseServiceClient
	conn       *grpc.ClientConn
}

// NewCourseClient 创建新的Course客户端
func NewCourseClient(conn *grpc.ClientConn) *CourseClient {
	grpcClient := course_pb.NewCourseServiceClient(conn)
	return &CourseClient{
		grpcClient: grpcClient,
		conn:       conn,
	}
}

// CreateCourse 创建新课程
func (cc *CourseClient) CreateCourse(ctx context.Context, course *dto.CreateCourseRequest) (int32, error) {
	logger.Debugln("创建课程请求到达course_client")
	logger.Debugf("user_id类型为: %T", ctx.Value("user_id"))

	// 构造请求
	req := &course_pb.CreateCourseRequest{
		Course: &course_pb.Course{
			Title:          course.Title,
			PaymentMethods: course.PaymentMethods,
			PriceMonthly:   course.PriceMonthly,
			PriceYearly:    course.PriceYearly,
			PriceLifetime:  course.PriceLifetime,
			Description:    course.Description,
			Status:         1, // 默认上架状态
			CreatedBy:      ctx.Value("user_id").(int32),
		},
	}

	// 调用gRPC方法
	resp, err := cc.grpcClient.CreateCourse(ctx, req)
	if err != nil {
		return 0, err
	}

	return resp.Id, nil
}

// GetCourseCount 获取课程总数
func (cc *CourseClient) GetCourseCount(ctx context.Context) (int32, error) {
	logger.Debugln("获取课程总数请求到达course_client")

	// 调用gRPC方法
	resp, err := cc.grpcClient.GetCourseCount(ctx, &emptypb.Empty{})
	if err != nil {
		return 0, err
	}

	return resp.Count, nil
}

// ListCourses 列出所有课程
func (cc *CourseClient) ListCourses(ctx context.Context,
	page, pageSize int32, keywords []string, categoryID int32,
) (*dto.ListCoursesResponse, error) {
	// 构造请求
	req := &course_pb.ListCoursesRequest{
		Page:       page,
		PageSize:   pageSize,
		Keywords:   keywords,
		CategoryId: categoryID,
	}
	logger.Debugln("列出所有课程请求到达course_client")
	// 调用gRPC方法
	resp, err := cc.grpcClient.ListCourses(ctx, req)
	if err != nil {
		return nil, err
	}

	var courses []*dto.CourseResponse
	for _, c := range resp.Courses {
		courses = append(courses, &dto.CourseResponse{
			ID:            c.Id,
			Title:         c.Title,
			CreatedByName: c.CreatedByName,
		})
	}

	return &dto.ListCoursesResponse{
		Total:   resp.Total,
		Courses: courses,
	}, nil
}

// GetCourseByID 通过ID获取课程信息
func (cc *CourseClient) GetCourseByID(ctx context.Context, courseID int32,
) (*dto.CourseResponse, error) {
	// 构造请求
	req := &course_pb.GetCourseByIDRequest{
		Id: courseID,
	}

	// 调用gRPC方法
	resp, err := cc.grpcClient.GetCourseByID(ctx, req)
	if err != nil {
		return nil, err
	}

	// 转换响应
	createdAt := resp.Course.CreatedAt.AsTime()
	updatedAt := resp.Course.UpdatedAt.AsTime()

	return &dto.CourseResponse{
		ID:             resp.Course.Id,
		Title:          resp.Course.Title,
		PaymentMethods: resp.Course.PaymentMethods,
		PriceMonthly:   resp.Course.PriceMonthly,
		PriceYearly:    resp.Course.PriceYearly,
		PriceLifetime:  resp.Course.PriceLifetime,
		Description:    resp.Course.Description,
		CoverImage:     resp.Course.CoverImage,
		VideoName:      resp.Course.VideoName,
		VideoUid:       resp.Course.VideoUid,
		VideoSuffix:    resp.Course.VideoSuffix,
		Status:         resp.Course.Status,
		CreatedBy:      resp.Course.CreatedBy,
		CreatedByName:  resp.Course.CreatedByName,
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
	}, nil
}

// UpdateCourse 更新课程信息
func (cc *CourseClient) UpdateCourse(
	ctx context.Context, courseID int32, course *dto.UpdateCourseRequest) error {
	// 构造请求
	req := &course_pb.UpdateCourseRequest{
		Course: &course_pb.Course{
			Id:             courseID,
			Title:          course.Title,
			PaymentMethods: course.PaymentMethods,
			PriceMonthly:   course.PriceMonthly,
			PriceYearly:    course.PriceYearly,
			PriceLifetime:  course.PriceLifetime,
			Description:    course.Description,
		},
	}

	// 调用gRPC方法
	_, err := cc.grpcClient.UpdateCourse(ctx, req)
	if err != nil {
		return err
	}

	return nil
}

// DeleteCourse 删除课程
func (cc *CourseClient) DeleteCourse(ctx context.Context, courseID int32) error {
	// 构造请求
	req := &course_pb.DeleteCourseRequest{
		Id: courseID,
	}

	// 调用gRPC方法
	_, err := cc.grpcClient.DeleteCourse(ctx, req)
	if err != nil {
		return err
	}

	return nil
}

// InitUpload
func (cc *CourseClient) InitUpload(
	ctx context.Context, courseID int32, r *dto.InitUploadRequest,
) (string, error) {
	logger.Debugln("生成上传URL请求到达course_client")

	// 构造请求
	req := &course_pb.InitUploadRequest{
		CourseId:    courseID,
		FileName:    r.FileName,
		ContentType: r.ContentType,
	}
	// 调用gRPC方法
	resp, err := cc.grpcClient.InitUpload(ctx, req)
	if err != nil {
		return "", err
	}

	return resp.Url, nil
}

// InitMultipartUpload 生成分片上传URL
func (cc *CourseClient) InitMultipartUpload(
	ctx context.Context, courseID int32, r *dto.InitMultipartUploadRequest,
) (string, error) {
	logger.Debugln("生成分片上传URL请求到达course_client")

	// 构造请求
	req := &course_pb.InitMultipartUploadRequest{
		CourseId:    courseID,
		FileName:    r.FileName,
		FileSize:    r.FileSize,
		ContentType: r.ContentType,
	}

	// 调用gRPC方法
	resp, err := cc.grpcClient.InitMultipartUpload(ctx, req)
	if err != nil {
		return "", err
	}

	return resp.Url, nil
}

// CompleteMultipartUpload 完成分片上传, 进行合并
func (cc *CourseClient) CompleteMultipartUpload(
	ctx context.Context, courseID int32, r *dto.CompleteMultipartUploadRequest,
) error {
	logger.Debugln("完成分片上传请求到达course_client")

	// 构造请求
	req := &course_pb.CompleteMultipartUploadRequest{
		CourseId: courseID,
		FileName: r.FileName,
		UploadId: r.UploadID,
	}

	// 调用gRPC方法
	_, err := cc.grpcClient.CompleteMultipartUpload(ctx, req)
	if err != nil {
		return err
	}

	return nil
}

// VerifyCourseAccess 确认课程访问权限
func (cc *CourseClient) VerifyCourseAccess(
	ctx context.Context, courseID int32,
) (bool, time.Time, bool, error) {
	logger.Debugln("确认课程视频访问权限请求到达course_client")

	// 构造请求
	req := &course_pb.VerifyCourseAccessRequest{
		UserId:   ctx.Value("user_id").(int32),
		CourseId: courseID,
	}

	// 调用gRPC方法
	resp, err := cc.grpcClient.VerifyCourseAccess(ctx, req)
	if err != nil {
		return false, time.Time{}, false, err
	}

	return resp.HasAccess, resp.ExpiresAt.AsTime(), resp.IsOwner, nil
}

// UpdateVideoInfo 更新课程视频路径
func (cc *CourseClient) UpdateVideoInfo(
	ctx context.Context, courseID int32, videoName string, videoUid string, videoSuffix string,
) error {
	logger.Debugln("更新课程视频路径请求到达course_client")

	// 构造请求
	req := &course_pb.UpdateVideoInfoRequest{
		CourseId:    courseID,
		VideoName:   videoName,
		VideoUid:    videoUid,
		VideoSuffix: videoSuffix,
	}

	// 调用gRPC方法
	_, err := cc.grpcClient.UpdateVideoInfo(ctx, req)
	if err != nil {
		return err
	}

	return nil
}

// GetCourseVideoPlayUrl 获取课程视频播放URL
func (cc *CourseClient) GetCourseVideoPlayUrl(
	ctx context.Context, courseID int32,
) ([]string, []string, error) {
	logger.Debugln("获取课程视频播放URL请求到达course_client")

	// 构造请求
	req := &course_pb.GetCourseVideoPlayUrlRequest{
		CourseId: courseID,
	}

	// 调用gRPC方法
	resp, err := cc.grpcClient.GetCourseVideoPlayUrl(ctx, req)
	if err != nil {
		return nil, nil, err
	}

	return resp.FileNames, resp.Urls, nil
}

// UpdateCoverImage 更新课程封面图片
func (cc *CourseClient) UpdateCoverImage(
	ctx context.Context, courseID int32, r *dto.UpdateCoverImageRequest,
) error {
	logger.Debugln("更新课程封面图片请求到达course_client")

	// 构造请求
	req := &course_pb.UpdateCoverImageRequest{
		CourseId: courseID,
		FileName: r.FileName,
	}

	// 调用gRPC方法
	_, err := cc.grpcClient.UpdateCoverImage(ctx, req)
	if err != nil {
		return err
	}

	return nil
}

// GetCourseCoverImageUrl 获取课程封面图片URL
func (cc *CourseClient) GetCourseCoverImageUrl(
	ctx context.Context, courseID int32,
) (string, error) {
	logger.Debugln("获取课程封面图片URL请求到达course_client")

	// 构造请求
	req := &course_pb.GetCourseCoverImageUrlRequest{
		CourseId: courseID,
	}

	// 调用gRPC方法
	resp, err := cc.grpcClient.GetCourseCoverImageUrl(ctx, req)
	if err != nil {
		return "", err
	}

	return resp.Url, nil
}

// BindCourseCategories 绑定课程分类
func (cc *CourseClient) BindCourseCategories(
	ctx context.Context, courseID int32, categoryIDs []int32,
) error {
	logger.Debugln("绑定课程分类请求到达course_client")

	// 构造请求
	req := &course_pb.BindCourseCategoriesRequest{
		CourseId:    courseID,
		CategoryIds: categoryIDs,
	}

	// 调用gRPC方法
	_, err := cc.grpcClient.BindCourseCategories(ctx, req)
	if err != nil {
		logger.Debugf("绑定课程分类失败: %v", err)
		return err
	}

	return nil
}

// RebindCourseCategories 重新绑定课程分类
func (cc *CourseClient) RebindCourseCategories(
	ctx context.Context, courseID int32, categoryIDs []int32,
) error {
	logger.Debugln("重新绑定课程分类请求到达course_client")

	// 构造请求
	req := &course_pb.RebindCourseCategoriesRequest{
		CourseId:    courseID,
		CategoryIds: categoryIDs,
	}

	// 调用gRPC方法
	_, err := cc.grpcClient.RebindCourseCategories(ctx, req)
	if err != nil {
		logger.Debugf("重新绑定课程分类失败: %v", err)
		return err
	}

	return nil
}

// GetCategoriesByCourseID 根据课程ID获取分类
func (cc *CourseClient) GetCategoriesByCourseID(ctx context.Context, courseID int32) (
	*dto.GetCategoriesByCourseIDResponse, error) {
	// 构造请求
	req := &course_pb.GetCategoriesByCourseIDRequest{CourseId: courseID}

	// 调用 gRPC 方法
	resp, err := cc.grpcClient.GetCategoriesByCourseID(ctx, req)
	if err != nil {
		logger.Debugf("根据课程ID获取分类失败: %v", err)
		return nil, err
	}

	return &dto.GetCategoriesByCourseIDResponse{
		CategoryIDs: resp.CategoryIds,
	}, nil
}

// GetMyPublishedCourses 获取用户发布的课程
func (cc *CourseClient) GetMyPublishedCourses(
	ctx context.Context, userID int32,
) (*dto.GetMyPublishedCoursesResponse, error) {
	logger.Debugln("获取用户发布的课程请求到达course_client")

	// 构造请求
	req := &course_pb.GetMyPublishedCoursesRequest{UserId: userID}

	// 调用 gRPC 方法
	resp, err := cc.grpcClient.GetMyPublishedCourses(ctx, req)
	if err != nil {
		logger.Debugf("获取用户发布的课程失败: %v", err)
		return nil, err
	}

	var courses []*dto.CourseOverview
	for _, course := range resp.Courses {
		courses = append(courses, &dto.CourseOverview{
			ID:          course.Id,
			Title:       course.Title,
			Description: course.Description,
		})
	}

	return &dto.GetMyPublishedCoursesResponse{
		Courses: courses,
	}, nil
}

// GetMyPurchasedCourses 获取用户已购买课程
func (cc *CourseClient) GetMyPurchasedCourses(
	ctx context.Context, userID int32,
) (*dto.GetMyPurchasedCoursesResponse, error) {
	logger.Debugln("获取用户已购买课程请求到达course_client")

	// 构造请求
	req := &course_pb.GetMyPurchasedCoursesRequest{UserId: userID}

	// 调用 gRPC 方法
	resp, err := cc.grpcClient.GetMyPurchasedCourses(ctx, req)
	if err != nil {
		logger.Debugf("获取用户已购买课程失败: %v", err)
		return nil, err
	}

	var courses []*dto.CourseOverview
	for _, course := range resp.Courses {
		courses = append(courses, &dto.CourseOverview{
			ID:          course.Id,
			Title:       course.Title,
			Description: course.Description,
		})
	}

	var expiresAt []time.Time
	for _, expires := range resp.ExpiresAt {
		expiresAt = append(expiresAt, expires.AsTime())
	}

	return &dto.GetMyPurchasedCoursesResponse{
		Courses:   courses,
		ExpiresAt: expiresAt,
	}, nil
}
