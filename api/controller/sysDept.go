package controller

import (
	"admin-go-api/api/entity"
	"admin-go-api/api/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

var sysDept entity.SysDept

// 新增部门
// @Summary 新增部门接口
// @Produce json
// @Description 新增部门接口
// @Param data body entity.SysDept true "data"
// @Success 200 {object} result.Result
// @router /api/dept/add [post]
func CreateSysDept(c *gin.Context) {
	//反序列化
	_ = c.BindJSON(&sysDept)
	service.SysDeptService().CreateSysDept(c, sysDept)
}

// 部门下拉列表
// @Summary 部门下拉列表接口
// @Produce json
// @Description 部门下拉列表接口
// @Success 200 {object} result.Result
// @router /api/dept/vo/list [get]
func QuerySysDeptVoList(c *gin.Context) {
	service.SysDeptService().QuerySysDeptVoList(c)
}

// 根据id查询部门
// @Summary 根据id查询部门接口
// @Produce json
// @Description 根据id查询部门接口
// @Param id query int true "ID"
// @Success 200 {object} result.Result
// @router /api/dept/info [get]
func GetSysDeptById(c *gin.Context) {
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

	service.SysDeptService().GetSysDeptById(c, Id)
}

// 修改部门
// @Summary 修改部门接口
// @Produce json
// @Description 修改部门接口
// @Param data body entity.SysDept true "data"
// @Success 200 {object} result.Result
// @router /api/dept/update [put]
func UpdateSysDept(c *gin.Context) {
	_ = c.BindJSON(&sysDept)
	service.SysDeptService().UpdateSysDept(c, sysDept)
}

// 根据id删除部门
// @Summary 根据id删除部门接口
// @Produce json
// @Description 根据id删除部门接口
// @Param data body entity.SysDeptIdDto true "data"
// @Success 200 {object} result.Result
// @router /api/dept/delete [delete]

func DeleteSysDeptById(c *gin.Context) {
	var dto entity.SysDeptIdDto
	_ = c.BindJSON(&dto)
	service.SysDeptService().DeleteSysDeptById(c, dto)
}

// 查询部门列表
// @Summary 查询部门列表接口
// @Produce json
// @Description 查询部门列表接口
// @Param deptName query string false "部门名称"
// @Param deptStatus query string false "部门状态"
// @Success 200 {object} result.Result
// @router /api/dept/list [get]
func GetSysDeptList(c *gin.Context) {
	DeptName := c.Query("deptName")
	DeptStatus := c.Query("deptStatus")
	service.SysDeptService().GetSysDeptList(c, DeptName, DeptStatus)
}
