package service

import (
	"common/logger"
	"logicserver/dao"
	"logicserver/model"
	"time"
)

// CourseService 提供课程相关的业务逻辑
type CourseService struct {
	courseDAO *dao.CourseDAO
	expiryDAO *dao.ExpiryDAO
}

// NewCourseService 创建CourseService实例
func NewCourseService(courseDAO *dao.CourseDAO, expiryDAO *dao.ExpiryDAO) *CourseService {
	return &CourseService{
		courseDAO: courseDAO,
		expiryDAO: expiryDAO,
	}
}

// GetCourseCount 获取课程总数
func (s *CourseService) GetCourseCount() (int32, error) {
	return s.courseDAO.GetCourseCount()
}

// GetCourseByID 根据课程ID获取课程信息
func (s *CourseService) GetCourseByID(id int32) (*model.Course, error) {
	return s.courseDAO.GetCourseByID(id)
}

// CreateCourse 创建新课程
func (s *CourseService) CreateCourse(course *model.Course) (int32, error) {
	return s.courseDAO.CreateCourse(course)
}

// UpdateCourse 更新课程信息
func (s *CourseService) UpdateCourse(course *model.Course) error {
	return s.courseDAO.UpdateCourse(course)
}

// DeleteCourse 删除课程
func (s *CourseService) DeleteCourse(id int32) error {
	return s.courseDAO.DeleteCourse(id)
}

// ListCourses 列出所有课程
func (s *CourseService) ListCourses(
	page, pageSize int32, keywords []string, categoryID int32,
) ([]*model.Course, int32, error) {
	return s.courseDAO.ListCourses(page, pageSize, keywords, categoryID)
}

// VerifyCourseAccess 验证用户对课程的访问权限
func (s *CourseService) VerifyCourseAccess(userID, courseID int32) (bool, *time.Time, bool, error) {
	isOwner, err := s.courseDAO.CheckIsOwner(userID, courseID)
	if isOwner {
		expiresAt := time.Time{}
		return true, &expiresAt, true, nil
	}
	hasAccess, expiresAt, err := s.expiryDAO.GetExpiryByUserAndCourseID(userID, courseID)
	return hasAccess, expiresAt, false, err
}

// UpdateVideoInfo 更新课程视频信息
func (s *CourseService) UpdateVideoInfo(courseID int32, videoName, videoUid, videoSuffix string) error {
	return s.courseDAO.UpdateVideoInfo(courseID, videoName, videoUid, videoSuffix)
}

// GetVideoPathByID 根据课程ID获取视频路径
func (s *CourseService) GetVideoPathsByID(courseID int32) (string, error) {
	return s.courseDAO.GetVideoPathsByID(courseID)
}

// UpdateCoverImage 更新课程封面图片路径
func (s *CourseService) UpdateCoverImage(courseID int32, url, fileName string) error {
	return s.courseDAO.UpdateCoverImage(courseID, url, fileName)
}

// BindCourseCategories 绑定课程与分类
func (s *CourseService) BindCourseCategories(courseID int32, categoryIDs []int32) error {
	return s.courseDAO.BindCourseCategories(courseID, categoryIDs)
}

// RebindCourseCategories 重新绑定课程与分类
func (s *CourseService) RebindCourseCategories(courseID int32, categoryIDs []int32) error {
	return s.courseDAO.RebindCourseCategories(courseID, categoryIDs)
}

// GetCategoriesByCourseID 根据课程ID获取分类
func (s *CourseService) GetCategoriesByCourseID(courseID int32) ([]int32, error) {
	categoryIDs, err := s.courseDAO.GetCategoriesByCourseID(courseID)
	if err != nil {
		logger.Debugf("根据课程ID获取分类失败: %v", err)
		return nil, err
	}

	return categoryIDs, nil
}

// GetMyPublishedCourses 获取用户发布的课程
func (s *CourseService) GetMyPublishedCourses(userID int32) ([]*model.Course, error) {
	return s.courseDAO.GetMyPublishedCourses(userID)
}

// GetMyPurchasedCourses 获取用户购买的课程
func (s *CourseService) GetMyPurchasedCourses(userID int32) ([]*model.Course, []*time.Time, error) {
	//TODO 第一步: 根据用户ID获取用户购买的课程
	courseIDs, expiresAt, err := s.expiryDAO.GetExpiriesByUserID(userID)
	if err != nil {
		logger.Debugf("根据用户ID获取购买的课程失败: %v", err)
		return nil, nil, err
	}
	//TODO 第二步：根据课程ID获取课程详情
	var purchasedCourses []*model.Course
	var validExpiresAt []*time.Time
	for i, courseID := range courseIDs {
		course, err := s.courseDAO.GetCourseByID(courseID)
		if err != nil {
			logger.Debugf("根据课程ID获取课程详情失败, 该课程已删除: %v", err)
			continue // 跳过已删除的课程
		}
		purchasedCourses = append(purchasedCourses, course)
		validExpiresAt = append(validExpiresAt, expiresAt[i])
	}
	return purchasedCourses, validExpiresAt, nil
}
