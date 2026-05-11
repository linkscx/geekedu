package controllers

import (
	"common/logger"
	"encoding/json"
	"fmt"
	"strconv"
	"webserver/client"
	"webserver/dto"
	"webserver/utils"

	pb "proto/question"

	"github.com/gin-gonic/gin"
)

// QuestionController 题目控制器
type QuestionController struct {
	QuestionClient *client.QuestionClient
	CourseClient   *client.CourseClient
}

// NewQuestionController 创建题目控制器
func NewQuestionController(questionClient *client.QuestionClient, courseClient *client.CourseClient) *QuestionController {
	return &QuestionController{
		QuestionClient: questionClient,
		CourseClient:   courseClient,
	}
}

// CreateQuestion 创建题目
func (qc *QuestionController) CreateQuestion(c *gin.Context) {
	logger.Debugln("收到创建题目请求")

	var req dto.CreateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Debugf("参数绑定失败: %v", err)
		utils.ParamError(c, "参数错误")
		return
	}

	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "未登录")
		return
	}

	question := &pb.Question{
		Title:     req.Title,
		Content:   req.Content,
		OptionA:   req.OptionA,
		OptionB:   req.OptionB,
		OptionC:   req.OptionC,
		OptionD:   req.OptionD,
		Answer:    req.Answer,
		Type:      req.Type,
		Language:  req.Language,
		CourseId:  req.CourseID,
		CreatedBy: userID.(int32),
	}

	id, err := qc.QuestionClient.CreateQuestion(c.Request.Context(), question)
	if err != nil {
		logger.Debugf("创建题目失败: %v", err)
		utils.InternalError(c, "创建题目失败")
		return
	}

	utils.Success(c, map[string]interface{}{
		"id": id,
	})
}

// UpdateQuestion 更新题目
func (qc *QuestionController) UpdateQuestion(c *gin.Context) {
	logger.Debugln("收到更新题目请求")

	var req dto.UpdateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Debugf("参数绑定失败: %v", err)
		utils.ParamError(c, "参数错误")
		return
	}

	question := &pb.Question{
		Id:       req.ID,
		Title:    req.Title,
		Content:  req.Content,
		OptionA:  req.OptionA,
		OptionB:  req.OptionB,
		OptionC:  req.OptionC,
		OptionD:  req.OptionD,
		Answer:   req.Answer,
		Type:     req.Type,
		Language: req.Language,
		CourseId: req.CourseID,
	}

	err := qc.QuestionClient.UpdateQuestion(c.Request.Context(), question)
	if err != nil {
		logger.Debugf("更新题目失败: %v", err)
		utils.InternalError(c, "更新题目失败")
		return
	}

	utils.Success(c, nil)
}

// GetQuestionByID 根据ID获取题目
func (qc *QuestionController) GetQuestionByID(c *gin.Context) {
	logger.Debugln("收到获取题目请求")

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.ParamError(c, "参数错误")
		return
	}

	question, err := qc.QuestionClient.GetQuestionByID(c.Request.Context(), int32(id))
	if err != nil {
		logger.Debugf("获取题目失败: %v", err)
		utils.InternalError(c, "获取题目失败")
		return
	}

	utils.Success(c, question)
}

// DeleteQuestion 删除题目
func (qc *QuestionController) DeleteQuestion(c *gin.Context) {
	logger.Debugln("收到删除题目请求")

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.ParamError(c, "参数错误")
		return
	}

	err = qc.QuestionClient.DeleteQuestion(c.Request.Context(), int32(id))
	if err != nil {
		logger.Debugf("删除题目失败: %v", err)
		utils.InternalError(c, "删除题目失败")
		return
	}

	utils.Success(c, nil)
}

// ListQuestions 获取题目列表
func (qc *QuestionController) ListQuestions(c *gin.Context) {
	logger.Debugln("收到获取题目列表请求")

	pageStr := c.Query("page")
	pageSizeStr := c.Query("page_size")
	courseIDStr := c.Query("course_id")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize <= 0 {
		pageSize = 20
	}

	courseID, err := strconv.Atoi(courseIDStr)
	if err != nil {
		courseID = 0
	}

	resp, err := qc.QuestionClient.ListQuestions(c.Request.Context(), int32(page), int32(pageSize), int32(courseID))
	if err != nil {
		logger.Debugf("获取题目列表失败: %v", err)
		utils.InternalError(c, "获取题目列表失败")
		return
	}

	utils.Success(c, map[string]interface{}{
		"total":     resp.Total,
		"questions": resp.Questions,
	})
}

// AIGenerateQuestions AI生成题目（SSE流式返回）
func (qc *QuestionController) AIGenerateQuestions(c *gin.Context) {
	logger.Debugln("收到AI生成题目请求")

	var req dto.AIGenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Debugf("参数绑定失败: %v", err)
		utils.ParamError(c, "参数错误")
		return
	}

	// 设置SSE响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	params := &pb.AIGenerateParam{
		Count:                  req.Count,
		Type:                   req.Type,
		Difficulty:             req.Difficulty,
		Language:               req.Language,
		CourseId:               req.CourseID,
		AdditionalRequirements: req.AdditionalRequirements,
	}

	// 调用gRPC客户端生成题目
	questions, err := qc.QuestionClient.AIGenerateQuestions(c.Request.Context(), params)
	if err != nil {
		logger.Debugf("AI生成题目失败: %v", err)
		// SSE错误格式
		c.SSEvent("error", gin.H{"message": "AI生成题目失败"})
		return
	}

	// 逐个发送题目
	for _, question := range questions {
		// 转换为DTO格式，确保字段名为snake_case
		questionDTO := dto.QuestionResponse{
			ID:       question.Id,
			Title:    question.Title,
			Content:  question.Content,
			OptionA:  question.OptionA,
			OptionB:  question.OptionB,
			OptionC:  question.OptionC,
			OptionD:  question.OptionD,
			Answer:   question.Answer,
			Type:     question.Type,
			Language: question.Language,
			CourseID: question.CourseId,
		}
		questionData, _ := json.Marshal(questionDTO)
		fmt.Fprintf(c.Writer, "data: %s\n\n", questionData)
		c.Writer.Flush()
	}

	// 发送完成信号
	fmt.Fprintf(c.Writer, "data: [DONE]\n\n")
	c.Writer.Flush()
}

// GetQuestionsByCourseID 根据课程ID获取题目列表
func (qc *QuestionController) GetQuestionsByCourseID(c *gin.Context) {
	logger.Debugln("收到根据课程ID获取题目列表请求")

	courseIDStr := c.Param("course_id")
	courseID, err := strconv.Atoi(courseIDStr)
	if err != nil {
		utils.ParamError(c, "参数错误")
		return
	}

	// 验证用户是否有权限访问该课程的题目（已购买或是课程拥有者）
	hasAccess, _, isOwner, err := qc.CourseClient.VerifyCourseAccess(c.Request.Context(), int32(courseID))
	if err != nil {
		logger.Debugf("验证课程访问权限失败: %v", err)
		utils.InternalError(c, "验证课程访问权限失败")
		return
	}

	if !hasAccess && !isOwner {
		logger.Debugf("用户无权访问课程题目: user_id=%v, course_id=%v", c.GetInt32("user_id"), courseID)
		utils.Forbidden(c, "请购买课程后查看题目")
		return
	}

	questions, err := qc.QuestionClient.GetQuestionsByCourseID(c.Request.Context(), int32(courseID))
	if err != nil {
		logger.Debugf("获取课程题目失败: %v", err)
		utils.InternalError(c, "获取课程题目失败")
		return
	}

	utils.Success(c, questions)
}
