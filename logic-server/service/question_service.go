package service

import (
	"context"
	"encoding/json"
	"fmt"
	"logicserver/dao"
	"logicserver/model"
	"os"
	"strings"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

type QuestionService struct {
	questionDAO *dao.QuestionDAO
	courseDAO   *dao.CourseDAO
	aiConfig    struct {
		apiKey   string
		apiURL   string
		apiModel string
	}
}

func NewQuestionService(questionDAO *dao.QuestionDAO, courseDAO *dao.CourseDAO) *QuestionService {
	svc := &QuestionService{
		questionDAO: questionDAO,
		courseDAO:   courseDAO,
	}

	// Load AI config from environment
	svc.aiConfig.apiKey = os.Getenv("OpenAI_API_KEY")
	svc.aiConfig.apiURL = os.Getenv("OpenAI_API_URL")
	svc.aiConfig.apiModel = os.Getenv("OpenAI_API_MODEL")

	return svc
}

// CreateQuestion 创建题目
func (s *QuestionService) CreateQuestion(ctx context.Context, question *model.Question) (int32, error) {
	return s.questionDAO.CreateQuestion(ctx, question)
}

// UpdateQuestion 更新题目
func (s *QuestionService) UpdateQuestion(ctx context.Context, question *model.Question) error {
	return s.questionDAO.UpdateQuestion(ctx, question)
}

// GetQuestionByID 根据ID获取题目
func (s *QuestionService) GetQuestionByID(ctx context.Context, id int32) (*model.Question, error) {
	return s.questionDAO.GetQuestionByID(ctx, id)
}

// DeleteQuestion 删除题目
func (s *QuestionService) DeleteQuestion(ctx context.Context, id int32) error {
	return s.questionDAO.DeleteQuestion(ctx, id)
}

// ListQuestions 获取题目列表
func (s *QuestionService) ListQuestions(ctx context.Context, page, pageSize int32, courseID int32) ([]model.Question, int64, error) {
	return s.questionDAO.ListQuestions(ctx, page, pageSize, courseID)
}

// GetQuestionsByCourseID 根据课程ID获取题目列表
func (s *QuestionService) GetQuestionsByCourseID(ctx context.Context, courseID int32) ([]model.Question, error) {
	return s.questionDAO.GetQuestionsByCourseID(ctx, courseID)
}

// AIGenerateQuestions AI生成题目
func (s *QuestionService) AIGenerateQuestions(ctx context.Context, count int32, qType, difficulty string, language []string, courseID int32, additionalRequirements string) ([]model.Question, error) {
	// 获取课程详情
	var courseInfo string
	if courseID > 0 {
		course, err := s.courseDAO.GetCourseByID(courseID)
		if err == nil && course != nil {
			courseInfo = fmt.Sprintf("课程标题：%s\n课程简介：%s\n课程时长：%d分钟",
				course.Title,
				func() string {
					if course.Description != nil {
						return *course.Description
					}
					return "暂无简介"
				}(),
				course.Duration,
			)
		}
	}

	// Build prompt
	prompt := s.buildPrompt(count, qType, difficulty, language, courseInfo, additionalRequirements)

	// Call OpenAI API
	response, err := s.chatWithAI(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("调用AI接口失败: %w", err)
	}

	// Parse response
	questions, err := s.parseAIResponse(response, qType, language, courseID)
	if err != nil {
		return nil, fmt.Errorf("解析AI响应失败: %w", err)
	}

	return questions, nil
}

// buildPrompt 构建AI提示词
func (s *QuestionService) buildPrompt(count int32, qType, difficulty string, language []string, courseInfo, additionalRequirements string) string {
	languageStr := strings.Join(language, "\", \"")
	if languageStr == "" {
		languageStr = "不限"
	}

	courseInfoStr := ""
	if courseInfo != "" {
		courseInfoStr = courseInfo
	}

	additionalReqStr := ""
	if additionalRequirements != "" {
		additionalReqStr = additionalRequirements
	}

	prompt := fmt.Sprintf(`请按照以下要求生成%d道编程题目：
0. 最重要的一点：你回答的所有内容，我会用Go语言的json.Unmarshal([]byte(response), &questions)来解析，所以你回答的内容必须确保能被go的json.Unmarshal正确解析。
1. 题目类型：%s
2. 难度：%s
3. 适用语言：["%s"]
4. 输出格式（必须严格遵守JSON格式，数组形式）：
[
  {
    "title": "题目标题（不超过50字）",
    "content": "题目详细描述（包含题干、要求）",
    "optionA": "选项A（编程题填空字符串）",
    "optionB": "选项B（编程题填空字符串）",
    "optionC": "选项C（编程题填空字符串）",
    "optionD": "选项D（编程题填空字符串）",
    "answer": ["正确答案（单选题为单个元素，多选题为多个元素，编程题为空字符串, 仅填A、B、C、D）"],
    "type": "%s",
    "language": ["%s"]
  }
]
5. 这是我使用Go语言的json.Unmarshal([]byte(response), &questions)来解析的questions结构体定义:
type Question struct {
	ID        int32          json:"id"
	Title     string         json:"title"
	Content   string         json:"content"
	OptionA   string         json:"optionA"
	OptionB   string         json:"optionB"
	OptionC   string         json:"optionC"
	OptionD   string         json:"optionD"
	Answer    []string       json:"answer"
	Type      string         json:"type"
	Language  []string       json:"language"
}
6. 要求：
- 题目内容符合指定难度和语言特性
- 答案准确无误
- 编程题需提供可运行的代码作为答案
- 选项题需保证选项唯一/多个正确（对应单选/多选）
- 内容不要包含Markdown格式，代码直接给出即可，不要使用代码块标记
- 适用语言可能为空，表示不限语言，也可能为多个;
----适用语言为空时，每道题从(Go, JavaScript, Python, Java, C, C++, React, Node.js)中随机选择
----适用语言为多个时，每道题可以同时包含多个语言（最后给我的language也需要是多个），也可以仅包含一种语言，只要题目数量总和满足要求即可
- 特别注意：严格按照指定JSON格式输出，不要添加额外内容
- 特别注意：严格按照指定JSON格式输出，遵循 JSON 转义规范，像 \s 非法的转义字符不要添加
- 特别注意：题目中若给了代码，就要给我代码完整内容（带换行，不要多行代码放在同一行），不要省略
- 特别注意：选项要用optionA、optionB、optionC、optionD字段表示，不要写在题目内容里
- 确保你的所有输出能被Go语言的json.Unmarshal([]byte(response), &questions)解析
7. 生成题目时参考该主题：
%s
8. 补充要求：%s
`,
		count,
		qType,
		difficulty,
		languageStr,
		qType,
		languageStr,
		courseInfoStr,
		additionalReqStr,
	)

	return prompt
}

// chatWithAI 调用OpenAI API
func (s *QuestionService) chatWithAI(ctx context.Context, prompt string) (string, error) {
	client := openai.NewClient(
		option.WithAPIKey(s.aiConfig.apiKey),
		option.WithBaseURL(s.aiConfig.apiURL),
	)

	chatCompletion, err := client.Chat.Completions.New(
		ctx,
		openai.ChatCompletionNewParams{
			Messages: []openai.ChatCompletionMessageParamUnion{
				openai.UserMessage(prompt),
			},
			Model: openai.ChatModel(s.aiConfig.apiModel),
		},
	)

	if err != nil {
		return "", err
	}

	return chatCompletion.Choices[0].Message.Content, nil
}

// parseAIResponse 解析AI响应
func (s *QuestionService) parseAIResponse(response, qType string, language []string, courseID int32) ([]model.Question, error) {
	type AIQuestion struct {
		Title    string   `json:"title"`
		Content  string   `json:"content"`
		OptionA  string   `json:"optionA"`
		OptionB  string   `json:"optionB"`
		OptionC  string   `json:"optionC"`
		OptionD  string   `json:"optionD"`
		Answer   []string `json:"answer"`
		Type     string   `json:"type"`
		Language []string `json:"language"`
	}

	var aiQuestions []AIQuestion
	if err := json.Unmarshal([]byte(response), &aiQuestions); err != nil {
		fmt.Printf("解析AI响应失败: %v, 原始文本:\n%s\n", err, response)
		return nil, fmt.Errorf("解析AI响应失败: %w", err)
	}

	questions := make([]model.Question, 0, len(aiQuestions))
	for _, aq := range aiQuestions {
		answerJSON, err := dao.StringSliceToJSON(aq.Answer)
		if err != nil {
			return nil, fmt.Errorf("转换答案失败: %w", err)
		}

		languageJSON, err := dao.StringSliceToJSON(aq.Language)
		if err != nil {
			return nil, fmt.Errorf("转换语言失败: %w", err)
		}

		question := model.Question{
			Title:    aq.Title,
			Content:  aq.Content,
			OptionA:  aq.OptionA,
			OptionB:  aq.OptionB,
			OptionC:  aq.OptionC,
			OptionD:  aq.OptionD,
			Answer:   answerJSON,
			Type:     aq.Type,
			Language: languageJSON,
			CourseID: courseID,
		}

		questions = append(questions, question)
	}

	return questions, nil
}
