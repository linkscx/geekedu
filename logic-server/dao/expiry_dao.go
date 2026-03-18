package dao

import (
	"common/logger"
	"logicserver/model"
	"time"

	"gorm.io/gorm"
)

// ExpiryDAO 处理用户已购课程有效期表的数据库操作
type ExpiryDAO struct {
	db *gorm.DB
}

// NewExpiryDAO 创建一个新的 ExpiryDAO 实例
func NewExpiryDAO(db *gorm.DB) *ExpiryDAO {
	return &ExpiryDAO{
		db: db,
	}
}

// AddOrUpdateExpiry 更新用户已购课程记录
func (e *ExpiryDAO) AddOrUpdateExpiry(userID, courseID int32, duration int32) error {
	var existingExpiry model.Expiry
	e.db.Where("user_id = ? AND course_id = ?", userID, courseID).
		First(&existingExpiry)
	// 若记录存在，更新有效期
	if existingExpiry.ID != 0 {
		if duration == -1 { // 永久付费
			existingExpiry.ValidUntil = nil
		} else {
			// 如果当前有效期在未来，则在此基础上延长；否则从当前时间开始计算
			if existingExpiry.ValidUntil != nil && existingExpiry.ValidUntil.After(time.Now()) {
				newTime := existingExpiry.ValidUntil.AddDate(0, int(duration), 0)
				existingExpiry.ValidUntil = &newTime
			} else {
				newTime := time.Now().AddDate(0, int(duration), 0)
				existingExpiry.ValidUntil = &newTime
			}
		}
		err := e.db.Save(&existingExpiry).Error
		if err != nil {
			return err
		}
		return nil
	}
	// 若记录不存在，创建新记录
	var t *time.Time
	if duration == -1 { // 永久付费
		t = nil
	} else {
		t = new(time.Time)
		*t = time.Now().AddDate(0, int(duration), 0)
	}
	newExpiry := model.Expiry{
		UserID:     userID,
		CourseID:   courseID,
		ValidUntil: t,
		Status:     1,
	}
	if err := e.db.Create(&newExpiry).Error; err != nil {
		return err
	}
	return nil
}

// GetExpiryByUserAndCourseID 根据ID获取用户已购课程记录
func (e *ExpiryDAO) GetExpiryByUserAndCourseID(UserID, CourseID int32) (
	bool, *time.Time, error) {
	var expiry model.Expiry
	if err := e.db.First(&expiry, "user_id = ? AND course_id = ?", UserID, CourseID).Error; err != nil {
		return false, nil, err
	}
	if expiry.Status == 1 {
		if expiry.ValidUntil == nil {
			return true, &time.Time{}, nil
		}
		return true, expiry.ValidUntil, nil
	}
	logger.Debugf("用户ID=%d对课程ID=%d的访问权限被禁用", UserID, CourseID)
	return false, nil, nil
}

// GetExpiriesByUserID 根据用户ID获取用户购买的课程ID和有效期
func (e *ExpiryDAO) GetExpiriesByUserID(userID int32) ([]int32, []*time.Time, error) {
	var expiries []model.Expiry
	if err := e.db.Where("user_id = ? AND status = 1", userID).
		Find(&expiries).Error; err != nil {
		return nil, nil, err
	}
	var courseIDs []int32
	var expiresAt []*time.Time
	for _, expiry := range expiries {
		courseIDs = append(courseIDs, expiry.CourseID)
		expiresAt = append(expiresAt, expiry.ValidUntil)
	}
	return courseIDs, expiresAt, nil
}
