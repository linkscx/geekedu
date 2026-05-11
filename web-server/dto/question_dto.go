package dto

// CreateQuestionRequest 创建题目请求
type CreateQuestionRequest struct {
	Title    string   `json:"title" binding:"required"`
	Content  string   `json:"content" binding:"required"`
	OptionA  string   `json:"option_a"`
	OptionB  string   `json:"option_b"`
	OptionC  string   `json:"option_c"`
	OptionD  string   `json:"option_d"`
	Answer   []string `json:"answer" binding:"required"`
	Type     string   `json:"type" binding:"required"`
	Language []string `json:"language"`
	CourseID int32    `json:"course_id" binding:"required"`
}

// UpdateQuestionRequest 更新题目请求
type UpdateQuestionRequest struct {
	ID       int32    `json:"id" binding:"required"`
	Title    string   `json:"title" binding:"required"`
	Content  string   `json:"content" binding:"required"`
	OptionA  string   `json:"option_a"`
	OptionB  string   `json:"option_b"`
	OptionC  string   `json:"option_c"`
	OptionD  string   `json:"option_d"`
	Answer   []string `json:"answer" binding:"required"`
	Type     string   `json:"type" binding:"required"`
	Language []string `json:"language"`
	CourseID int32    `json:"course_id" binding:"required"`
}

// AIGenerateRequest AI生成题目请求
type AIGenerateRequest struct {
	Count                  int32    `json:"count" binding:"required,min=1,max=10"`
	Type                   string   `json:"type" binding:"required"`
	Difficulty             string   `json:"difficulty" binding:"required"`
	Language               []string `json:"language"`
	CourseID               int32    `json:"course_id" binding:"required"`
	AdditionalRequirements string   `json:"additional_requirements"`
}

// QuestionResponse 题目响应（用于SSE流式返回）
type QuestionResponse struct {
	ID       int32    `json:"id"`
	Title    string   `json:"title"`
	Content  string   `json:"content"`
	OptionA  string   `json:"option_a"`
	OptionB  string   `json:"option_b"`
	OptionC  string   `json:"option_c"`
	OptionD  string   `json:"option_d"`
	Answer   []string `json:"answer"`
	Type     string   `json:"type"`
	Language []string `json:"language"`
	CourseID int32    `json:"course_id"`
}
