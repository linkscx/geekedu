package service

import (
	"common/logger"
	"crypto/tls"
	"fmt"
	"net/smtp"
	"os"
	"strconv"
	"strings"
)

// EmailService 邮件服务
type EmailService struct {
	smtpHost     string
	smtpPort     int
	smtpUser     string
	smtpPassword string
	smtpFrom     string
}

// NewEmailService 创建邮件服务实例
func NewEmailService() *EmailService {
	port, err := strconv.Atoi(os.Getenv("SMTP_PORT"))
	if err != nil {
		port = 587 // 使用默认端口（STARTTLS）
		logger.Warnf("SMTP_PORT 解析失败，使用默认端口 587: %v", err)
	}
	return &EmailService{
		smtpHost:     os.Getenv("SMTP_HOST"),
		smtpPort:     port,
		smtpUser:     os.Getenv("SMTP_USER"),
		smtpPassword: os.Getenv("SMTP_PASSWORD"),
		smtpFrom:     os.Getenv("SMTP_FROM"),
	}
}

// SendPaymentConfirmation 发送支付确认邮件
func (s *EmailService) SendPaymentConfirmation(email, orderNumber string, amount float64) error {
	subject := "支付成功确认 - GeekEdu"
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>支付成功！</h2>
			<p>您好，</p>
			<p>您的订单已支付成功。</p>
			<p><strong>订单号：</strong>%s</p>
			<p><strong>支付金额：</strong>¥%.2f</p>
			<p>感谢您的购买！</p>
			<br>
			<p>GeekEdu 团队</p>
		</body>
		</html>
	`, orderNumber, amount)

	return s.sendEmail(email, subject, body)
}

// SendCourseAccessGuide 发送课程访问指南邮件
func (s *EmailService) SendCourseAccessGuide(email, courseName string) error {
	subject := "课程访问指南 - " + courseName
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>欢迎学习《%s》</h2>
			<p>您好，</p>
			<p>您已成功购买课程《%s》，现在可以开始学习了！</p>
			<h3>学习建议：</h3>
			<ul>
				<li>建议按照课程章节顺序学习</li>
				<li>遇到问题可以在讨论区提问</li>
				<li>完成课后练习巩固知识</li>
			</ul>
			<p>如有任何问题，请联系客服。</p>
			<br>
			<p>祝学习愉快！</p>
			<p>GeekEdu 团队</p>
		</body>
		</html>
	`, courseName, courseName)

	return s.sendEmail(email, subject, body)
}

// SendWelcomeEmail 发送欢迎邮件
func (s *EmailService) SendWelcomeEmail(email, username string) error {
	subject := "欢迎加入 GeekEdu！"
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>欢迎加入 GeekEdu，%s！</h2>
			<p>您好，</p>
			<p>感谢您注册 GeekEdu 在线学习平台。</p>
			<h3>快速入门：</h3>
			<ul>
				<li>浏览我们的课程目录，找到感兴趣的课程</li>
				<li>完善您的个人资料</li>
				<li>加入学习社区，与其他学员交流</li>
			</ul>
			<p>开始您的学习之旅吧！</p>
			<br>
			<p>GeekEdu 团队</p>
		</body>
		</html>
	`, username)

	return s.sendEmail(email, subject, body)
}

// SendVideoUploadNotification 发送视频上传通知邮件
func (s *EmailService) SendVideoUploadNotification(email, courseName string) error {
	subject := "视频上传成功 - " + courseName
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>视频上传成功</h2>
			<p>您好，</p>
			<p>您为课程《%s》上传的视频已成功处理。</p>
			<p>学员现在可以观看该视频了。</p>
			<br>
			<p>GeekEdu 团队</p>
		</body>
		</html>
	`, courseName)

	return s.sendEmail(email, subject, body)
}

// sendEmail 发送邮件的底层实现
func (s *EmailService) sendEmail(to, subject, body string) error {
	// 检查配置
	if s.smtpHost == "" || s.smtpPort == 0 {
		logger.Warn("邮件服务未配置，跳过发送邮件")
		logger.Infof("模拟发送邮件: to=%s, subject=%s", to, subject)
		return nil
	}

	// 构建邮件内容
	message := []byte(fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/html; charset=UTF-8\r\n"+
			"\r\n"+
			"%s\r\n",
		s.smtpFrom, to, subject, body,
	))

	// SMTP 认证
	auth := smtp.PlainAuth("", s.smtpUser, s.smtpPassword, s.smtpHost)

	// 连接 SMTP 服务器
	addr := fmt.Sprintf("%s:%d", s.smtpHost, s.smtpPort)

	// 如果是 587 端口，使用 STARTTLS
	if s.smtpPort == 587 {
		return s.sendEmailWithTLS(addr, auth, to, message)
	}

	// 发送邮件
	err := smtp.SendMail(addr, auth, s.smtpFrom, []string{to}, message)
	if err != nil {
		logger.Errorf("发送邮件失败: %v", err)
		return fmt.Errorf("发送邮件失败: %w", err)
	}

	logger.Infof("邮件发送成功: to=%s, subject=%s", to, subject)
	return nil
}

// sendEmailWithTLS 使用 STARTTLS 发送邮件（适用于 587 端口）
func (s *EmailService) sendEmailWithTLS(addr string, auth smtp.Auth, to string, message []byte) error {
	// 提取主机名
	host := strings.Split(addr, ":")[0]

	// 先建立普通 TCP 连接
	client, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("连接 SMTP 服务器失败: %w", err)
	}
	defer client.Close()

	// 发送 STARTTLS 命令升级到 TLS
	tlsConfig := &tls.Config{
		ServerName: host,
	}
	if err = client.StartTLS(tlsConfig); err != nil {
		return fmt.Errorf("STARTTLS 失败: %w", err)
	}

	// 认证
	if err = client.Auth(auth); err != nil {
		return fmt.Errorf("SMTP 认证失败: %w", err)
	}

	// 设置发件人（提取纯邮箱地址，去掉显示名称）
	fromAddr := s.extractEmailAddress(s.smtpFrom)
	if err = client.Mail(fromAddr); err != nil {
		return fmt.Errorf("设置发件人失败: %w", err)
	}

	// 设置收件人
	if err = client.Rcpt(to); err != nil {
		return fmt.Errorf("设置收件人失败: %w", err)
	}

	// 发送邮件内容
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("获取数据写入器失败: %w", err)
	}

	_, err = w.Write(message)
	if err != nil {
		return fmt.Errorf("写入邮件内容失败: %w", err)
	}

	err = w.Close()
	if err != nil {
		return fmt.Errorf("关闭数据写入器失败: %w", err)
	}

	logger.Infof("邮件发送成功: to=%s", to)
	return nil
}

// extractEmailAddress 从 "Name <email@example.com>" 格式中提取纯邮箱地址
func (s *EmailService) extractEmailAddress(addr string) string {
	// 如果包含 < 和 >，提取中间的邮箱地址
	if strings.Contains(addr, "<") && strings.Contains(addr, ">") {
		start := strings.Index(addr, "<")
		end := strings.Index(addr, ">")
		if start < end {
			return strings.TrimSpace(addr[start+1 : end])
		}
	}
	// 否则返回原地址（去除空格）
	return strings.TrimSpace(addr)
}
