// 岗位控制层
package controller

import (
	"admin-go-api/api/entity"
	"admin-go-api/api/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

var sysPost entity.SysPost

// 新增岗位
// @Summary 新增岗位接口
// @Produce json
// @Description 新增岗位接口
// @Param data body entity.SysPost true "data"
// @Success 200 {object} result.Result
// @router /api/post/add [post]

func CreateSysPost(c *gin.Context) {
	//BindJSON反序列化，它做了以下事情
	//读取请求体（c.Request.Body）；
	//解析为 JSON；
	//将 JSON 字段映射到 sysPost 结构体的字段（基于 json tag）；
	//如果解析失败（如类型不匹配、非法 JSON），会返回错误（但你用 _ = 忽略了错误！⚠️）
	_ = c.BindJSON(&sysPost)
	service.SysPostService().CreateSysPost(c, sysPost)
}

//修改岗位
//@Summary 修改岗位接口
//Produce json
//Description 修改岗位接口
//Param data body entity.SysPost true "data"
//@Success 200 {object} result.Result
//@router /api/post/update [put]

func UpdateSysPost(c *gin.Context) {
	_ = c.BindJSON(&sysPost)
	service.SysPostService().UpdateSysPost(c, sysPost)
}

// 根据id查询岗位
// @Summary 根据id查询岗位
// @Produce json
// @Description 根据id查询岗位
// @Param Id query int true "ID"
// @Success 200 {object} result.Result
// @router /api/post/info [get]

func GetSysPostById(c *gin.Context) {
	//c.Query()获取url中的查询参数
	idStr := c.Query("id")
	if idStr == "" {
		//构造一个 JSON 格式的 HTTP 响应，并立即发送给客户端（通常是前端）。
		//设置 HTTP 状态码为 400；
		//设置响应头 Content-Type: application/json; charset=utf-8；
		//把 {"error": "缺少 id 参数"} 转成 JSON 字符串；
		//通过 HTTP 协议把这个响应发回给发起请求的前端（浏览器、Axios、Fetch、小程序等）
		//一旦调用 c.JSON()，请求就结束了！后续代码如果还想执行，必须用 return 阻止继续往下走，否则可能引发 重复写入响应（multiple write headers） 错误。
		//gin.H{"error": "缺少 id 参数"}等价于map[string]interface{}{"error": "缺少 id 参数"}
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 id 参数"})
		return
	}
	//strconv 是 Go 标准库中的字符串转换包。
	//Atoi = Alpha to Integer（其实是 ASCII to Integer），用于将字符串转为 int 类型。
	Id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id 必须是整数"})
		return
	}

	// 可选：校验 id 是否合法（如 > 0）
	if Id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id 必须大于 0"})
		return
	}

	service.SysPostService().GetSysPostById(c, Id)
}

// 根据id删除岗位
// @Summary 根据id删除岗位接口
// @Produce json
// @Description 根据id删除岗位接口
// @Param data body entity.SysPostIdDto true "data"
// @Success 200 {object} result.Result
// @router /api/post/delete [delete]
func DeleteSysPostById(c *gin.Context) {
	var dto entity.SysPostIdDto
	_ = c.BindJSON(&dto)
	service.SysPostService().DeleteSysPostById(c, dto)
}

// 批量删除岗位
// @Summary 批量删除岗位接口
// @Produce json
// @Description 批量删除岗位接口
// @Param data body entity.DelSysPostDto true "data"
// @Success 200 {object} result.Result
// @router /api/post/batch/delete [delete]
func BatchDeleteSysPost(c *gin.Context) {
	var dto entity.DelSysPostDto
	_ = c.BindJSON(&dto)
	service.SysPostService().BatchDeleteSysPost(c, dto)
}

// 岗位状态修改
// @Summary 岗位状态修改接口
// @Produce json
// @Description 岗位状态修改接口
// @Param data body entity.UpdateSysPostStatusDto true "data"
// @Success 200 {object} result.Result
// @router /api/post/updateStatus [put]
func UpdateSysPostStatus(c *gin.Context) {
	var dto entity.UpdateSysPostStatusDto
	_ = c.BindJSON(&dto)
	service.SysPostService().UpdateSysPostStatus(c, dto)
}

// 分页查询岗位列表
// @Summary 分页查询岗位列表
// @Produce json
// @Description 分页查询岗位列表
// @Param PageNum query int false "分页数"
// @Param PageSize query int false "每页数"
// @Param PostName query string false "岗位名称"
// @Param PostStatus query string false "状态：1->启用,2->禁用"
// @Param BeginTime query string false "开始时间"
// @Param EndTime query string false "结束时间"
// @Success 200 {object} result.Result
// @router /api/post/list [get]
func GetSysPostList(c *gin.Context) {
	PageNum, _ := strconv.Atoi(c.Query("page_num"))
	PageSize, _ := strconv.Atoi(c.Query("page_size"))
	PostName := c.Query("post_name")
	PostStatus := c.Query("post_status")
	BeginTme := c.Query("begin_time")
	EndTme := c.Query("end_time")
	service.SysPostService().GetSysPostList(c, PageNum, PageSize, PostName, PostStatus, BeginTme, EndTme)
}

// 岗位下拉列表
func QuerySysPostVoList(c *gin.Context) {
	service.SysPostService().QuerySysPostVoList(c)
}
