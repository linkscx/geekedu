package dao

import (
	"context"
	"encoding/json"
	"fmt"
	"logicserver/model"

	"gorm.io/gorm"
)

type QuestionDAO struct {
	db *gorm.DB
}

func NewQuestionDAO(db *gorm.DB) *QuestionDAO {
	return &QuestionDAO{db: db}
}

// CreateQuestion 创建题目
func (dao *QuestionDAO) CreateQuestion(ctx context.Context, question *model.Question) (int32, error) {
	if err := dao.db.WithContext(ctx).Create(question).Error; err != nil {
		return 0, fmt.Errorf("创建题目失败: %w", err)
	}
	return question.ID, nil
}

// UpdateQuestion 更新题目
func (dao *QuestionDAO) UpdateQuestion(ctx context.Context, question *model.Question) error {
	if err := dao.db.WithContext(ctx).Save(question).Error; err != nil {
		return fmt.Errorf("更新题目失败: %w", err)
	}
	return nil
}

// GetQuestionByID 根据ID获取题目
func (dao *QuestionDAO) GetQuestionByID(ctx context.Context, id int32) (*model.Question, error) {
	var question model.Question
	if err := dao.db.WithContext(ctx).Where("id = ?", id).First(&question).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("题目不存在")
		}
		return nil, fmt.Errorf("查询题目失败: %w", err)
	}
	return &question, nil
}

// DeleteQuestion 删除题目
func (dao *QuestionDAO) DeleteQuestion(ctx context.Context, id int32) error {
	if err := dao.db.WithContext(ctx).Delete(&model.Question{}, id).Error; err != nil {
		return fmt.Errorf("删除题目失败: %w", err)
	}
	return nil
}

// ListQuestions 获取题目列表
func (dao *QuestionDAO) ListQuestions(ctx context.Context, page, pageSize int32, courseID int32) ([]model.Question, int64, error) {
	var questions []model.Question
	var total int64

	query := dao.db.WithContext(ctx).Model(&model.Question{})

	if courseID > 0 {
		query = query.Where("course_id = ?", courseID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计题目数量失败: %w", err)
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(int(offset)).Limit(int(pageSize)).Order("created_at DESC").Find(&questions).Error; err != nil {
		return nil, 0, fmt.Errorf("查询题目列表失败: %w", err)
	}

	return questions, total, nil
}

// GetQuestionsByCourseID 根据课程ID获取题目列表
func (dao *QuestionDAO) GetQuestionsByCourseID(ctx context.Context, courseID int32) ([]model.Question, error) {
	var questions []model.Question
	if err := dao.db.WithContext(ctx).Where("course_id = ?", courseID).Order("created_at DESC").Find(&questions).Error; err != nil {
		return nil, fmt.Errorf("查询课程题目失败: %w", err)
	}
	return questions, nil
}

// Helper functions to convert between []string and JSON string
func StringSliceToJSON(slice []string) (string, error) {
	if len(slice) == 0 {
		return "[]", nil
	}
	data, err := json.Marshal(slice)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func JSONToStringSlice(jsonStr string) ([]string, error) {
	if jsonStr == "" {
		return []string{}, nil
	}
	var slice []string
	if err := json.Unmarshal([]byte(jsonStr), &slice); err != nil {
		return nil, err
	}
	return slice, nil
}
