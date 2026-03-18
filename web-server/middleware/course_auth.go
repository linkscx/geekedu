package middleware

import (
	"common/logger"
	"strconv"
	"webserver/client"
	"webserver/utils"

	"github.com/gin-gonic/gin"
)

// CourseAccessAuth 课程访问权限认证中间件
func CourseAccessAuth(cc *client.CourseClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求参数中获取课程ID
		courseID, err := strconv.Atoi(c.Query("course_id"))
		if err != nil {
			utils.Success(c, nil)
			c.Abort()
			return
		}

		// 将参数保存到上下文
		c.Set("course_id", int32(courseID))

		hasAccess, expiresAt, isOwner, err := cc.VerifyCourseAccess(
			c.Request.Context(), int32(courseID),
		)
		if err != nil || (!hasAccess && !isOwner) {
			logger.Debugf("课程视频访问权限认证失败，user_id=%v, course_id=%v, err=%v",
				c.GetInt32("user_id"), courseID, err,
			)
			// 课程视频访问权限认证失败, 但无需返回错误, 仅返回空数据
			utils.Success(c, nil)
			c.Abort()
			return
		}

		logger.Debugf("课程视频访问权限认证通过，user_id=%v, course_id=%v, expires_at=%v, is_owner=%v",
			c.GetInt32("user_id"), courseID, expiresAt, isOwner,
		)

		// 将过期时间存储在上下文中，供后续处理使用
		c.Set("expires_at", expiresAt)
		c.Set("is_owner", isOwner)
		c.Next()
	}
}

// CourseOwnerAuth 课程所有者认证中间件
func CourseOwnerAuth(cc *client.CourseClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取请求参数
		courseIDStr := c.Param("id")
		courseID, err := strconv.Atoi(courseIDStr)
		if err != nil || courseID <= 0 {
			logger.Debugln("课程所有者认证失败: 无效的课程ID参数")
			utils.ParamError(c, "课程所有者认证失败: 无效的课程ID参数")
			return
		}
		// 将课程ID写入上下文
		c.Set("course_id", int32(courseID))

		_, _, isOwner, err := cc.VerifyCourseAccess(
			c.Request.Context(), int32(courseID),
		)

		if err != nil || !isOwner {
			logger.Debugf("课程所有者认证失败，user_id=%v, course_id=%v, err=%v",
				c.GetInt32("user_id"), courseID, err,
			)
			utils.Forbidden(c, "您不是课程所有者，无法执行此操作")
			c.Abort()
			return
		}

		logger.Debugf("课程所有者认证通过，user_id=%v, course_id=%v",
			c.GetInt32("user_id"), courseID,
		)

		c.Next()
	}
}
