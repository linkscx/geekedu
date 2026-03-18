package dao

import (
	"common/logger"
	"logicserver/model"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// CourseDAO 课程数据访问对象
type CourseDAO struct {
	DB *gorm.DB
}

// NewCourseDAO 创建课程DAO实例
func NewCourseDAO(db *gorm.DB) *CourseDAO {
	return &CourseDAO{DB: db}
}

// CreateCourse 创建课程
func (dao *CourseDAO) CreateCourse(course *model.Course) (int32, error) {
	if err := dao.DB.Create(course).Error; err != nil {
		logger.Debugf("创建课程失败: %v", err)
		return 0, err
	}

	return course.ID, nil
}

// GetCourseCount 获取课程总数
func (dao *CourseDAO) GetCourseCount() (int32, error) {
	var count int64
	if err := dao.DB.Model(&model.Course{}).Count(&count).Error; err != nil {
		logger.Debugf("获取课程总数失败: %v", err)
		return 0, err
	}
	return int32(count), nil
}

// GetCourseByID 根据ID获取课程
func (dao *CourseDAO) GetCourseByID(id int32) (*model.Course, error) {
	var course model.Course
	if err := dao.DB.First(&course, id).Error; err != nil {
		logger.Debugf("根据ID获取课程失败: %v", err)
		return nil, err
	}
	return &course, nil
}

// UpdateCourse 更新课程, 仅更新非零字段
func (dao *CourseDAO) UpdateCourse(course *model.Course) error {
	if err := dao.DB.Updates(course).Error; err != nil {
		logger.Debugf("更新课程失败: %v", err)
		return err
	}
	return nil
}

// DeleteCourse 删除课程
func (dao *CourseDAO) DeleteCourse(id int32) error {
	if err := dao.DB.Delete(&model.Course{}, id).Error; err != nil {
		logger.Debugf("删除课程失败: %v", err)
		return err
	}
	return nil
}

// ListCourses 列出所有课程
func (dao *CourseDAO) ListCourses(
	page, pageSize int32, keywords []string, categoryID int32,
) ([]*model.Course, int32, error) {
	var courses []*model.Course
	var total int64

	query := dao.DB.Model(&model.Course{})

	// 类别过滤
	if categoryID != 0 { // 如果指定了类别ID，则进行过滤; 为0则全部类别
		subQuery := dao.DB.Model(&model.CourseCategoryRelation{}).
			Select("course_id").
			Where("category_id = ?", categoryID)
		query = query.Where("id IN (?)", subQuery)
	}

	// 关键词过滤
	if len(keywords) > 0 {
		for _, keyword := range keywords {
			likePattern := "%" + keyword + "%"
			query = query.Where("title LIKE ?", likePattern)
		}
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		logger.Debugf("获取课程总数失败: %v", err)
		return nil, 0, err
	}

	// 分页查询
	if err := query.
		Offset(int((page - 1) * pageSize)).
		Limit(int(pageSize)).
		Find(&courses).Error; err != nil {
		logger.Debugf("列出课程失败: %v", err)
		return nil, 0, err
	}

	return courses, int32(total), nil
}

// UpdateVideoInfo 更新课程视频信息
func (dao *CourseDAO) UpdateVideoInfo(courseID int32, videoName, videoUid, videoSuffix string) error {
	var course model.Course
	if err := dao.DB.First(&course, courseID).Error; err != nil {
		logger.Debugf("根据ID获取课程失败: %v", err)
		return err
	}

	course.VideoName = &videoName
	course.VideoUID = &videoUid
	course.VideoSuffix = &videoSuffix

	if err := dao.DB.Save(&course).Error; err != nil {
		logger.Debugf("更新课程视频信息失败: %v", err)
		return err
	}

	return nil
}

// GetVideoPathByID 根据课程ID获取视频路径
func (dao *CourseDAO) GetVideoPathsByID(courseID int32) (string, error) {
	var course model.Course
	if err := dao.DB.First(&course, courseID).Error; err != nil {
		logger.Debugf("根据ID获取课程失败: %v", err)
		return "", err
	}

	if course.VideoUID == nil || course.VideoSuffix == nil {
		return "", nil
	}

	videoUIDs := strings.Split(*course.VideoUID, ",")
	videoSuffixs := strings.Split(*course.VideoSuffix, ",")

	var videoPaths []string
	for i, uid := range videoUIDs {
		videoPaths = append(videoPaths, "videos/"+strconv.Itoa(int(courseID))+"/"+uid+"."+videoSuffixs[i])
	}

	return strings.Join(videoPaths, ","), nil
}

// UpdateCoverImage 更新课程封面图片路径
func (dao *CourseDAO) UpdateCoverImage(courseID int32, utl, fileName string) error {
	var course model.Course
	if err := dao.DB.First(&course, courseID).Error; err != nil {
		logger.Debugf("根据ID获取课程失败: %v", err)
		return err
	}

	course.CoverImage = &utl
	course.CoverPath = &fileName
	expiryAt := time.Now().AddDate(0, 0, 7) // 设置封面图片过期时间为7天后
	course.CoverExpireAt = &expiryAt

	if err := dao.DB.Save(&course).Error; err != nil {
		logger.Debugf("更新课程封面图片路径失败: %v", err)
		return err
	}

	return nil
}

// GetCategoriesByCourseID 根据课程ID获取课程分类关系
func (dao *CourseDAO) GetCategoriesByCourseID(courseID int32) ([]int32, error) {
	var relations []model.CourseCategoryRelation
	if err := dao.DB.Where("course_id = ?", courseID).Find(&relations).Error; err != nil {
		logger.Debugf("根据课程ID获取课程分类关系失败: %v", err)
		return nil, err
	}

	var categoryIDs []int32
	for _, relation := range relations {
		categoryIDs = append(categoryIDs, relation.CategoryID)
	}

	// 升序排序
	sort.Slice(categoryIDs, func(i, j int) bool {
		return categoryIDs[i] < categoryIDs[j]
	})

	return categoryIDs, nil
}

// BindCourseCategories 绑定课程与分类的多对多关系
func (dao *CourseDAO) BindCourseCategories(courseID int32, categoryIDs []int32) error {
	var relation []model.CourseCategoryRelation
	for _, categoryID := range categoryIDs {
		relation = append(relation, model.CourseCategoryRelation{
			CourseID:   courseID,
			CategoryID: categoryID,
		})
	}

	if err := dao.DB.Create(&relation).Error; err != nil {
		logger.Debugf("绑定课程与分类关系失败: %v", err)
		return err
	}

	return nil
}

// RebindCourseCategories 重新绑定课程与分类的多对多关系
func (dao *CourseDAO) RebindCourseCategories(courseID int32, categoryIDs []int32) error {
	// 查询原本的绑定关系
	existCategoryIDs, err := dao.GetCategoriesByCourseID(courseID)
	if err != nil {
		logger.Debugf("查询原本的绑定关系失败: %v", err)
		return err
	}

	// 排序
	sort.Slice(categoryIDs, func(i, j int) bool {
		return categoryIDs[i] < categoryIDs[j]
	})

	logger.Debugf("课程ID: %d, 原绑定分类IDs: %v, 新绑定分类IDs: %v", courseID, existCategoryIDs, categoryIDs)

	// 比较是否有变化
	if len(existCategoryIDs) == len(categoryIDs) {
		same := true
		for i := range existCategoryIDs {
			if existCategoryIDs[i] != categoryIDs[i] {
				same = false
				break
			}
		}
		// 如果绑定关系没有变化，则直接返回
		if same {
			logger.Debugf("课程与分类绑定关系没有变化，无需更新, courseID: %d", courseID)
			return nil
		}
	}

	// 先删除已有的绑定关系
	if err := dao.DB.Where("course_id = ?", courseID).Delete(&model.CourseCategoryRelation{}).Error; err != nil {
		logger.Debugf("删除课程与分类关系失败: %v", err)
		return err
	}

	// 然后创建新的绑定关系
	return dao.BindCourseCategories(courseID, categoryIDs)
}

// CheckIsOwner 检查用户是否是课程的创建者
func (dao *CourseDAO) CheckIsOwner(userID, courseID int32) (bool, error) {
	var count int64
	if err := dao.DB.Model(&model.Course{}).Where("id = ? AND created_by = ?",
		courseID, userID).Count(&count).Error; err != nil {
		logger.Debugf("检查用户是否是课程创建者失败: %v", err)
		return false, err
	}
	return count > 0, nil
}

// GetMyPublishedCourses 获取用户发布的课程
func (dao *CourseDAO) GetMyPublishedCourses(userID int32) ([]*model.Course, error) {
	var courses []*model.Course
	if err := dao.DB.Where("created_by = ?", userID).Find(&courses).Error; err != nil {
		logger.Debugf("根据用户ID获取用户发布的课程失败: %v", err)
		return nil, err
	}
	return courses, nil
}
