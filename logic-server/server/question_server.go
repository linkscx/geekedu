package server

import (
	"common/logger"
	"context"
	"logicserver/dao"
	"logicserver/model"
	"logicserver/service"
	pb "proto/question"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type QuestionServer struct {
	pb.UnimplementedQuestionServiceServer
	questionService *service.QuestionService
}

func NewQuestionServer(questionService *service.QuestionService) *QuestionServer {
	return &QuestionServer{
		questionService: questionService,
	}
}

// CreateQuestion 创建题目
func (s *QuestionServer) CreateQuestion(ctx context.Context, req *pb.CreateQuestionRequest) (*pb.CreateQuestionResponse, error) {
	question := &model.Question{
		Title:     req.Question.Title,
		Content:   req.Question.Content,
		OptionA:   req.Question.OptionA,
		OptionB:   req.Question.OptionB,
		OptionC:   req.Question.OptionC,
		OptionD:   req.Question.OptionD,
		Type:      req.Question.Type,
		CourseID:  req.Question.CourseId,
		CreatedBy: req.Question.CreatedBy,
	}

	// Convert []string to JSON
	answerJSON, err := dao.StringSliceToJSON(req.Question.Answer)
	if err != nil {
		return nil, err
	}
	question.Answer = answerJSON

	languageJSON, err := dao.StringSliceToJSON(req.Question.Language)
	if err != nil {
		return nil, err
	}
	question.Language = languageJSON

	id, err := s.questionService.CreateQuestion(ctx, question)
	if err != nil {
		return nil, err
	}

	return &pb.CreateQuestionResponse{Id: id}, nil
}

// UpdateQuestion 更新题目
func (s *QuestionServer) UpdateQuestion(ctx context.Context, req *pb.UpdateQuestionRequest) (*pb.UpdateQuestionResponse, error) {
	question := &model.Question{
		ID:        req.Question.Id,
		Title:     req.Question.Title,
		Content:   req.Question.Content,
		OptionA:   req.Question.OptionA,
		OptionB:   req.Question.OptionB,
		OptionC:   req.Question.OptionC,
		OptionD:   req.Question.OptionD,
		Type:      req.Question.Type,
		CourseID:  req.Question.CourseId,
		CreatedBy: req.Question.CreatedBy,
	}

	// Convert []string to JSON
	answerJSON, err := dao.StringSliceToJSON(req.Question.Answer)
	if err != nil {
		return nil, err
	}
	question.Answer = answerJSON

	languageJSON, err := dao.StringSliceToJSON(req.Question.Language)
	if err != nil {
		return nil, err
	}
	question.Language = languageJSON

	err = s.questionService.UpdateQuestion(ctx, question)
	if err != nil {
		return nil, err
	}

	return &pb.UpdateQuestionResponse{Success: true}, nil
}

// GetQuestionByID 根据ID获取题目
func (s *QuestionServer) GetQuestionByID(ctx context.Context, req *pb.GetQuestionByIDRequest) (*pb.GetQuestionByIDResponse, error) {
	question, err := s.questionService.GetQuestionByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &pb.GetQuestionByIDResponse{
		Question: s.modelToProto(question),
	}, nil
}

// DeleteQuestion 删除题目
func (s *QuestionServer) DeleteQuestion(ctx context.Context, req *pb.DeleteQuestionRequest) (*pb.DeleteQuestionResponse, error) {
	err := s.questionService.DeleteQuestion(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &pb.DeleteQuestionResponse{Success: true}, nil
}

// ListQuestions 获取题目列表
func (s *QuestionServer) ListQuestions(ctx context.Context, req *pb.ListQuestionsRequest) (*pb.ListQuestionsResponse, error) {
	questions, total, err := s.questionService.ListQuestions(ctx, req.Page, req.PageSize, req.CourseId)
	if err != nil {
		return nil, err
	}

	pbQuestions := make([]*pb.Question, 0, len(questions))
	for i := range questions {
		pbQuestions = append(pbQuestions, s.modelToProto(&questions[i]))
	}

	return &pb.ListQuestionsResponse{
		Total:     int32(total),
		Questions: pbQuestions,
	}, nil
}

// AIGenerateQuestions AI生成题目
func (s *QuestionServer) AIGenerateQuestions(ctx context.Context, req *pb.AIGenerateQuestionsRequest) (*pb.AIGenerateQuestionsResponse, error) {
	logger.Debugf("AIGenerateQuestions: %v", req)
	questions, err := s.questionService.AIGenerateQuestions(
		ctx,
		req.Params.Count,
		req.Params.Type,
		req.Params.Difficulty,
		req.Params.Language,
		req.Params.CourseId,
		req.Params.AdditionalRequirements,
	)
	if err != nil {
		return nil, err
	}

	pbQuestions := make([]*pb.Question, 0, len(questions))
	for i := range questions {
		pbQuestions = append(pbQuestions, s.modelToProto(&questions[i]))
	}

	return &pb.AIGenerateQuestionsResponse{
		Questions: pbQuestions,
	}, nil
}

// GetQuestionsByCourseID 根据课程ID获取题目列表
func (s *QuestionServer) GetQuestionsByCourseID(ctx context.Context, req *pb.GetQuestionsByCourseIDRequest) (*pb.GetQuestionsByCourseIDResponse, error) {
	questions, err := s.questionService.GetQuestionsByCourseID(ctx, req.CourseId)
	if err != nil {
		return nil, err
	}

	pbQuestions := make([]*pb.Question, 0, len(questions))
	for i := range questions {
		pbQuestions = append(pbQuestions, s.modelToProto(&questions[i]))
	}

	return &pb.GetQuestionsByCourseIDResponse{
		Questions: pbQuestions,
	}, nil
}

// modelToProto 将model转换为proto
func (s *QuestionServer) modelToProto(question *model.Question) *pb.Question {
	answer, _ := dao.JSONToStringSlice(question.Answer)
	language, _ := dao.JSONToStringSlice(question.Language)

	pbQuestion := &pb.Question{
		Id:        question.ID,
		Title:     question.Title,
		Content:   question.Content,
		OptionA:   question.OptionA,
		OptionB:   question.OptionB,
		OptionC:   question.OptionC,
		OptionD:   question.OptionD,
		Answer:    answer,
		Type:      question.Type,
		Language:  language,
		CourseId:  question.CourseID,
		CreatedBy: question.CreatedBy,
	}

	if question.CreatedAt != nil {
		pbQuestion.CreatedAt = timestamppb.New(*question.CreatedAt)
	}
	if question.UpdatedAt != nil {
		pbQuestion.UpdatedAt = timestamppb.New(*question.UpdatedAt)
	}

	return pbQuestion
}
