package controller

import (
	"admin-go-api/api/entity"
	"admin-go-api/api/service"
	"github.com/gin-gonic/gin"
)

// Login
// @Summary 用户登录接口
// @Produce json
// @Description 用户登录接口
// @Param data body entity.LoginDto true "data"
// @Success 200 {object} result.Result
// @router /api/login [post]
func Login(c *gin.Context) {
	var dto entity.LoginDto
	//读取 HTTP 请求的 Body（请求体）,自动将 JSON 数据 反序列化（unmarshal） 到 dto 这个结构体中
	_ = c.BindJSON(&dto)
	service.SysAdminService().Login(c, dto)
}
