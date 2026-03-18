package server

import (
	"common/logger"
	"context"
	"logicserver/model"
	"logicserver/service"
	"path/filepath"
	course_pb "proto/course"
	"strings"
	"time"

	"github.com/golang/protobuf/ptypes/timestamp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// CourseServer 实现课程相关的gRPC服务
type CourseServer struct {
	courseService *service.CourseService
	ossService    *service.OSSService
	userService   *service.UserService
	course_pb.UnimplementedCourseServiceServer
}

// NewCourseServer 创建CourseServer实例
func NewCourseServer(courseService *service.CourseService,
	ossService *service.OSSService, userService *service.UserService) *CourseServer {
	return &CourseServer{
		courseService: courseService,
		ossService:    ossService,
		userService:   userService,
	}
}

// GetCourseCount 获取课程总数
func (s *CourseServer) GetCourseCount(ctx context.Context, req *emptypb.Empty) (
	*course_pb.GetCourseCountResponse, error) {
	count, err := s.courseService.GetCourseCount()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "获取课程总数失败: %v", err)
	}
	return &course_pb.GetCourseCountResponse{
		Count: count,
	}, nil
}

// GetCourseByID 根据课程ID获取课程信息
func (s *CourseServer) GetCourseByID(ctx context.Context, req *course_pb.GetCourseByIDRequest,
) (*course_pb.GetCourseByIDResponse, error) {
	course, err := s.courseService.GetCourseByID(req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "获取课程失败: %v", err)
	}
	if course == nil {
		return nil, status.Errorf(codes.NotFound, "课程未找到")
	}

	var createdAt, updatedAt *timestamppb.Timestamp
	if course.CreatedAt != nil {
		createdAt = timestamppb.New(*course.CreatedAt)
	}
	if course.UpdatedAt != nil {
		updatedAt = timestamppb.New(*course.UpdatedAt)
	}
	user, err := s.userService.GetUserByID(course.CreatedBy)
	createdByName := "未知用户"
	if err == nil && user != nil {
		createdByName = user.Username
	}
	var description, videoName, videoUID, videoSuffix string
	if course.Description != nil {
		description = *course.Description
	}
	if course.VideoName != nil {
		videoName = *course.VideoName
	}
	if course.VideoUID != nil {
		videoUID = *course.VideoUID
	}
	if course.VideoSuffix != nil {
		videoSuffix = *course.VideoSuffix
	}
	return &course_pb.GetCourseByIDResponse{
		Course: &course_pb.Course{
			Id:             course.ID,
			Title:          course.Title,
			PaymentMethods: strings.Split(course.PaymentMethods, ","),
			PriceMonthly:   course.PriceMonthly,
			PriceYearly:    course.PriceYearly,
			PriceLifetime:  course.PriceLifetime,
			Description:    description,
			VideoName:      videoName,
			VideoUid:       videoUID,
			VideoSuffix:    videoSuffix,
			Status:         course.Status,
			CreatedBy:      course.CreatedBy,
			CreatedByName:  createdByName,
			CreatedAt:      createdAt,
			UpdatedAt:      updatedAt,
		},
	}, nil
}

// CreateCourse 创建新课程
func (s *CourseServer) CreateCourse(ctx context.Context, req *course_pb.CreateCourseRequest) (*course_pb.CreateCourseResponse, error) {
	course := &model.Course{
		Title:          req.Course.Title,
		PaymentMethods: strings.Join(req.Course.PaymentMethods, ","),
		PriceMonthly:   req.Course.PriceMonthly,
		PriceYearly:    req.Course.PriceYearly,
		PriceLifetime:  req.Course.PriceLifetime,
		Description:    &req.Course.Description,
		Status:         req.Course.Status,
		CreatedBy:      req.Course.CreatedBy,
	}
	id, err := s.courseService.CreateCourse(course)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "创建课程失败: %v", err)
	}
	return &course_pb.CreateCourseResponse{
		Id: id,
	}, nil
}

// UpdateCourse 更新课程信息
func (s *CourseServer) UpdateCourse(ctx context.Context, req *course_pb.UpdateCourseRequest) (*course_pb.UpdateCourseResponse, error) {
	course := &model.Course{
		ID:             req.Course.Id,
		Title:          req.Course.Title,
		PaymentMethods: strings.Join(req.Course.PaymentMethods, ","),
		PriceMonthly:   req.Course.PriceMonthly,
		PriceYearly:    req.Course.PriceYearly,
		PriceLifetime:  req.Course.PriceLifetime,
		Description:    &req.Course.Description,
	}
	err := s.courseService.UpdateCourse(course)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "更新课程失败: %v", err)
	}
	return &course_pb.UpdateCourseResponse{
		Success: true,
	}, nil
}

// DeleteCourse 删除课程
func (s *CourseServer) DeleteCourse(ctx context.Context, req *course_pb.DeleteCourseRequest) (*course_pb.DeleteCourseResponse, error) {
	err := s.courseService.DeleteCourse(req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "删除课程失败: %v", err)
	}
	return &course_pb.DeleteCourseResponse{
		Success: true,
	}, nil
}

// ListCourses 列出所有课程
func (s *CourseServer) ListCourses(ctx context.Context, req *course_pb.ListCoursesRequest) (*course_pb.ListCoursesResponse, error) {
	logger.Debugln("列出所有课程请求到达course_server")
	courses, total, err := s.courseService.ListCourses(req.Page, req.PageSize, req.Keywords, req.CategoryId)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "列出课程失败: %v", err)
	}
	var courseList []*course_pb.Course
	for _, course := range courses {
		// 获取创建者名称
		user, err := s.userService.GetUserByID(course.CreatedBy)
		createdByName := "未知用户"
		if err == nil && user != nil {
			createdByName = user.Username
		}
		courseList = append(courseList, &course_pb.Course{
			Id:            course.ID,
			Title:         course.Title,
			CreatedByName: createdByName,
		})
	}
	return &course_pb.ListCoursesResponse{
		Total:   total,
		Courses: courseList,
	}, nil
}

// InitUpload 生成上传预签名URL
func (s *CourseServer) InitUpload(
	ctx context.Context, req *course_pb.InitUploadRequest,
) (*course_pb.InitUploadResponse, error) {
	url, err := s.ossService.InitUpload(req.CourseId, req.FileName, req.ContentType)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "生成上传预签名URL失败: %v", err)
	}
	return &course_pb.InitUploadResponse{
		Url: url,
	}, nil
}

// InitMultipartUpload 生成分片上传预签名URL
func (s *CourseServer) InitMultipartUpload(
	ctx context.Context, req *course_pb.InitMultipartUploadRequest,
) (*course_pb.InitMultipartUploadResponse, error) {
	url, err := s.ossService.InitMultipartUpload(
		req.CourseId, req.FileName, req.FileSize, req.ContentType,
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "生成分片上传预签名URL失败: %v", err)
	}
	return &course_pb.InitMultipartUploadResponse{
		Url: url,
	}, nil
}

// CompleteMultipartUpload 完成分片上传合并
func (s *CourseServer) CompleteMultipartUpload(
	ctx context.Context, req *course_pb.CompleteMultipartUploadRequest,
) (*course_pb.CompleteMultipartUploadResponse, error) {
	err := s.ossService.CompleteMultipartUpload(req.CourseId, req.FileName, req.UploadId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "完成分片上传合并失败: %v", err)
	}
	return &course_pb.CompleteMultipartUploadResponse{
		Success: true,
	}, nil
}

// VerifyCourseAccess 确认课程访问权限
func (s *CourseServer) VerifyCourseAccess(
	ctx context.Context, req *course_pb.VerifyCourseAccessRequest,
) (*course_pb.VerifyCourseAccessResponse, error) {
	logger.Debugf("验证课程访问请求到达order_server: UserID=%d, CourseID=%d",
		req.UserId, req.CourseId)

	// 调用OrderService验证课程访问权限
	hasAccess, expiresAt, isOwner, err := s.courseService.VerifyCourseAccess(
		req.UserId, req.CourseId,
	)
	if err != nil {
		logger.Debugf("验证课程访问权限失败: %v", err)
		return nil, err
	}

	logger.Debugf(
		"课程访问权限验证成功, UserID=%d, CourseID=%d, HasAccess=%v, isOwner=%v",
		req.UserId, req.CourseId, hasAccess, isOwner)

	var expiresAtProto *timestamppb.Timestamp
	if expiresAt != nil {
		expiresAtProto = timestamppb.New(*expiresAt)
	}

	// 返回验证结果
	return &course_pb.VerifyCourseAccessResponse{
		HasAccess: hasAccess,
		ExpiresAt: expiresAtProto,
		IsOwner:   isOwner,
	}, nil
}

// UpdateVideoInfo 更新课程视频信息
func (s *CourseServer) UpdateVideoInfo(
	ctx context.Context, req *course_pb.UpdateVideoInfoRequest,
) (*course_pb.UpdateVideoInfoResponse, error) {
	err := s.courseService.UpdateVideoInfo(
		req.CourseId, req.VideoName, req.VideoUid, req.VideoSuffix,
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "更新课程视频信息失败: %v", err)
	}
	return &course_pb.UpdateVideoInfoResponse{
		Success: true,
	}, nil
}

// GetCourseVideoPlayUrl 获取课程视频播放URL
func (s *CourseServer) GetCourseVideoPlayUrl(
	ctx context.Context, req *course_pb.GetCourseVideoPlayUrlRequest,
) (*course_pb.GetCourseVideoPlayUrlResponse, error) {
	//TODO 第一步: 根据课程ID获取视频路径
	videoPathsStr, err := s.courseService.GetVideoPathsByID(req.CourseId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "获取课程视频信息失败: %v", err)
	}
	logger.Debugf("获取到的视频路径: %s", videoPathsStr)
	videoPaths := strings.Split(videoPathsStr, ",")
	var fileNames []string
	for _, path := range videoPaths {
		fileNames = append(fileNames, filepath.Base(path))
	}

	//TODO 第二步: 调用OSS服务获取视频播放URL
	duration := 60 * time.Minute
	urls, err := s.ossService.GetPresignedUrls(videoPaths, duration)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "获取课程视频播放URL失败: %v", err)
	}
	return &course_pb.GetCourseVideoPlayUrlResponse{
		FileNames: fileNames,
		Urls:      urls,
	}, nil
}

// UpdateCoverImage 更新课程封面图片Url到数据库
func (s *CourseServer) UpdateCoverImage(
	ctx context.Context, req *course_pb.UpdateCoverImageRequest,
) (*course_pb.UpdateCoverImageResponse, error) {
	//TODO 第一步: 从OSS服务获取封面图片Url	有效期7天
	duration := 7 * 24 * time.Hour
	urls, err := s.ossService.GetPresignedUrls([]string{req.FileName}, duration)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "获取课程封面图片Url失败: %v", err)
	}
	var url string
	if len(urls) > 0 {
		url = urls[0]
	}
	//TODO 第二步: 更新课程封面图片Url到数据库
	err = s.courseService.UpdateCoverImage(req.CourseId, url, req.FileName)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "更新课程封面图片Url失败: %v", err)
	}
	return &course_pb.UpdateCoverImageResponse{
		Success: true,
	}, nil
}

// GetCourseCoverImageUrl 获取课程封面图片Url
func (s *CourseServer) GetCourseCoverImageUrl(
	ctx context.Context, req *course_pb.GetCourseCoverImageUrlRequest,
) (*course_pb.GetCourseCoverImageUrlResponse, error) {
	//TODO 第一步: 根据课程ID获取封面图片路径
	var course *model.Course
	course, err := s.courseService.GetCourseByID(req.CourseId)
	if err != nil || course == nil {
		return nil, status.Errorf(codes.Internal, "获取课程封面图片路径失败: %v", err)
	}
	var coverImage, coverPath string
	if course.CoverImage != nil {
		coverImage = *course.CoverImage
	}
	if course.CoverPath != nil {
		coverPath = *course.CoverPath
	}
	if coverImage == "" || course.CoverExpireAt.Before(time.Now()) {
		//! 若需要更新数据库中的封面图片Url
		//TODO 第一步: 从OSS服务获取封面图片Url	有效期7天
		logger.Debugf("数据库中的课程封面图片Url需要更新, CourseID=%d", req.CourseId)
		if coverPath == "" {
			logger.Debugf("课程封面图片路径为空, CourseID=%d", req.CourseId)
			return nil, status.Errorf(codes.Internal, "课程封面图片路径为空, CourseID=%d", req.CourseId)
		}
		duration := 7 * 24 * time.Hour
		urls, err := s.ossService.GetPresignedUrls([]string{coverPath}, duration)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "获取课程封面图片Url失败: %v", err)
		}
		var url string
		if len(urls) > 0 {
			url = urls[0]
		}
		//TODO 第二步: 更新课程封面图片Url到数据库
		err = s.courseService.UpdateCoverImage(req.CourseId, url, coverPath)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "更新课程封面图片Url失败: %v", err)
		}
		return &course_pb.GetCourseCoverImageUrlResponse{
			Url: url,
		}, nil
	}
	//! 若不需要更新, 直接返回数据库中的封面图片Url
	logger.Debugf("数据库中的课程封面图片Url有效, 直接返回, CourseID=%d", req.CourseId)
	return &course_pb.GetCourseCoverImageUrlResponse{
		Url: coverImage,
	}, nil
}

// BindCourseCategories 绑定课程与分类的关系
func (s *CourseServer) BindCourseCategories(
	ctx context.Context, req *course_pb.BindCourseCategoriesRequest,
) (*course_pb.BindCourseCategoriesResponse, error) {
	err := s.courseService.BindCourseCategories(req.CourseId, req.CategoryIds)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "绑定课程与分类关系失败: %v", err)
	}
	return &course_pb.BindCourseCategoriesResponse{
		Success: true,
	}, nil
}

// RebindCourseCategories 重新绑定课程与分类的关系
func (s *CourseServer) RebindCourseCategories(
	ctx context.Context, req *course_pb.RebindCourseCategoriesRequest,
) (*course_pb.RebindCourseCategoriesResponse, error) {
	err := s.courseService.RebindCourseCategories(req.CourseId, req.CategoryIds)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "重新绑定课程与分类关系失败: %v", err)
	}
	return &course_pb.RebindCourseCategoriesResponse{
		Success: true,
	}, nil
}

// GetCategoriesByCourseID 处理根据课程ID获取分类的 gRPC 请求
func (s *CourseServer) GetCategoriesByCourseID(
	ctx context.Context, req *course_pb.GetCategoriesByCourseIDRequest) (
	*course_pb.GetCategoriesByCourseIDResponse, error) {
	categoryIDs, err := s.courseService.GetCategoriesByCourseID(req.CourseId)
	if err != nil {
		logger.Debugf("根据课程ID获取分类失败: %v", err)
		return nil, err
	}

	return &course_pb.GetCategoriesByCourseIDResponse{
		CategoryIds: categoryIDs,
	}, nil
}

// GetMyPublishedCourses 获取用户发布的课程
func (s *CourseServer) GetMyPublishedCourses(
	ctx context.Context, req *course_pb.GetMyPublishedCoursesRequest,
) (*course_pb.GetMyPublishedCoursesResponse, error) {
	logger.Debugf("获取用户发布的课程请求到达course_server, UserID=%d", req.UserId)

	//TODO 第一步: 根据用户ID获取用户发布的课程
	courses, err := s.courseService.GetMyPublishedCourses(req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "获取用户发布的课程失败: %v", err)
	}
	//TODO 第二步: 转换为课程概览
	var courseOverviews []*course_pb.CourseOverview
	for _, course := range courses {
		var description string
		if course.Description != nil {
			description = *course.Description
		}
		courseOverviews = append(courseOverviews, &course_pb.CourseOverview{
			Id:          course.ID,
			Title:       course.Title,
			Description: description,
		})
	}

	return &course_pb.GetMyPublishedCoursesResponse{
		Courses: courseOverviews,
	}, nil
}

// GetMyPurchasedCourses 获取用户购买的课程
func (s *CourseServer) GetMyPurchasedCourses(
	ctx context.Context, req *course_pb.GetMyPurchasedCoursesRequest,
) (*course_pb.GetMyPurchasedCoursesResponse, error) {
	logger.Debugf("获取用户购买的课程请求到达course_server, UserID=%d", req.UserId)

	// 根据用户ID获取用户购买的课程
	courses, expiresAt, err := s.courseService.GetMyPurchasedCourses(req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "获取用户购买的课程失败: %v", err)
	}
	// 转换为课程概览
	var courseOverviews []*course_pb.CourseOverview
	for _, course := range courses {
		var description string
		if course.Description != nil {
			description = *course.Description
		}
		courseOverviews = append(courseOverviews, &course_pb.CourseOverview{
			Id:          course.ID,
			Title:       course.Title,
			Description: description,
		})
	}

	// 转换为时间戳
	var expiresAtTimestamps []*timestamp.Timestamp
	for _, t := range expiresAt {
		if t == nil {
			t = &time.Time{}
		}
		expiresAtTimestamps = append(expiresAtTimestamps, timestamppb.New(*t))
	}

	return &course_pb.GetMyPurchasedCoursesResponse{
		Courses:   courseOverviews,
		ExpiresAt: expiresAtTimestamps,
	}, nil
}
