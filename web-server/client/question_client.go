package client

import (
	"context"
	"fmt"
	"time"

	pb "proto/question"

	"google.golang.org/grpc"
)

type QuestionClient struct {
	client pb.QuestionServiceClient
}

func NewQuestionClient(conn *grpc.ClientConn) *QuestionClient {
	return &QuestionClient{
		client: pb.NewQuestionServiceClient(conn),
	}
}

// CreateQuestion 创建题目
func (c *QuestionClient) CreateQuestion(ctx context.Context, question *pb.Question) (int32, error) {
	resp, err := c.client.CreateQuestion(ctx, &pb.CreateQuestionRequest{
		Question: question,
	})
	if err != nil {
		return 0, fmt.Errorf("创建题目失败: %w", err)
	}
	return resp.Id, nil
}

// UpdateQuestion 更新题目
func (c *QuestionClient) UpdateQuestion(ctx context.Context, question *pb.Question) error {
	_, err := c.client.UpdateQuestion(ctx, &pb.UpdateQuestionRequest{
		Question: question,
	})
	if err != nil {
		return fmt.Errorf("更新题目失败: %w", err)
	}
	return nil
}

// GetQuestionByID 根据ID获取题目
func (c *QuestionClient) GetQuestionByID(ctx context.Context, id int32) (*pb.Question, error) {
	resp, err := c.client.GetQuestionByID(ctx, &pb.GetQuestionByIDRequest{
		Id: id,
	})
	if err != nil {
		return nil, fmt.Errorf("获取题目失败: %w", err)
	}
	return resp.Question, nil
}

// DeleteQuestion 删除题目
func (c *QuestionClient) DeleteQuestion(ctx context.Context, id int32) error {
	_, err := c.client.DeleteQuestion(ctx, &pb.DeleteQuestionRequest{
		Id: id,
	})
	if err != nil {
		return fmt.Errorf("删除题目失败: %w", err)
	}
	return nil
}

// ListQuestions 获取题目列表
func (c *QuestionClient) ListQuestions(ctx context.Context, page, pageSize, courseID int32) (*pb.ListQuestionsResponse, error) {
	resp, err := c.client.ListQuestions(ctx, &pb.ListQuestionsRequest{
		Page:     page,
		PageSize: pageSize,
		CourseId: courseID,
	})
	if err != nil {
		return nil, fmt.Errorf("获取题目列表失败: %w", err)
	}
	return resp, nil
}

// AIGenerateQuestions AI生成题目 (with extended timeout)
func (c *QuestionClient) AIGenerateQuestions(ctx context.Context, params *pb.AIGenerateParam) ([]*pb.Question, error) {
	// Create a context with extended timeout for AI generation
	aiCtx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	resp, err := c.client.AIGenerateQuestions(aiCtx, &pb.AIGenerateQuestionsRequest{
		Params: params,
	})
	if err != nil {
		return nil, fmt.Errorf("AI生成题目失败: %w", err)
	}
	return resp.Questions, nil
}

// GetQuestionsByCourseID 根据课程ID获取题目列表
func (c *QuestionClient) GetQuestionsByCourseID(ctx context.Context, courseID int32) ([]*pb.Question, error) {
	resp, err := c.client.GetQuestionsByCourseID(ctx, &pb.GetQuestionsByCourseIDRequest{
		CourseId: courseID,
	})
	if err != nil {
		return nil, fmt.Errorf("获取课程题目失败: %w", err)
	}
	return resp.Questions, nil
}
