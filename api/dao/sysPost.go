// 部门数据层（数据库取数据）
package dao

import (
	"admin-go-api/api/entity"
	"admin-go-api/common/util"
	"time"
)

//点导入，它表示将 "admin-go-api/pkg/db" 包中的所有导出标识符（如变量、函数等）直接引入到当前包的命名空间中。
//因此，你可以直接使用 Db（而不是 db.Db）来访问该包中定义的 Db 变量（通常是一个 GORM 数据库连接实例）。
import . "admin-go-api/pkg/db"

// 根据编码查询
func GetSysPostByCode(postCode string) (sysPost entity.SysPost) {
	//查询第一条匹配记录，并将结果自动映射到 sysPost 结构体指针中。
	Db.Where("post_code=?", postCode).First(&sysPost)
	return sysPost
}

// 根据名称查询
func GetSysPostByName(postName string) (sysPost entity.SysPost) {
	Db.Where("post_name=?", postName).First(&sysPost)
	return sysPost
}

// 新增岗位
func CreateSysPost(sysPost entity.SysPost) bool {
	sysPostByCode := GetSysPostByCode(sysPost.PostCode)
	if sysPostByCode.ID > 0 {
		return false
	}
	sysPostByName := GetSysPostByName(sysPost.PostName)
	if sysPostByName.ID > 0 {
		return false
	}
	addSysPost := entity.SysPost{
		PostCode:   sysPost.PostCode,
		PostName:   sysPost.PostName,
		PostStatus: sysPost.PostStatus,
		CreateTime: util.HTime{Time: time.Now()},
		Remark:     sysPost.Remark,
	}
	tx := Db.Save(&addSysPost)
	if tx.RowsAffected > 0 {
		return true
	}
	return false
}

// 根据id查询岗位
func GetSysPostById(Id int) (sysPost entity.SysPost) {
	Db.Where("id=?", Id).First(&sysPost)
	return sysPost
}

// 修改岗位
func UpdateSysPost(post entity.SysPost) (sysPost entity.SysPost) {
	Db.First(&post, post.ID)
	sysPost.PostName = post.PostName
	sysPost.PostCode = post.PostCode
	sysPost.PostStatus = post.PostStatus
	if post.Remark != "" {
		sysPost.Remark = post.Remark
	}
	Db.Save(&sysPost)
	return sysPost
}

// 根据id删除岗位
func DeleteSysPostById(dto entity.SysPostIdDto) {
	//这是 GORM 的软删除或硬删除语法（取决于 SysPost 是否包含 gorm.DeletedAt 字段）。
	//&entity.SysPost{}：传入一个该类型的空实例指针，告诉 GORM 要操作的是 sys_posts 表（GORM 会根据结构体名推断表名）。
	//dto.Id：要删除的主键 ID。
	Db.Delete(&entity.SysPost{}, dto.Id)
}

// 批量删除岗位
func BatchDeleteSysPost(dto entity.DelSysPostDto) {
	Db.Where("id in (?)", dto.Ids).Delete(&entity.SysPost{})
}

// 修改状态
func UpdateSysPostStatus(dto entity.UpdateSysPostStatusDto) {
	var sysPost entity.SysPost
	Db.First(&sysPost, dto.Id)
	sysPost.PostStatus = dto.PostStatus
	Db.Save(&sysPost)
}

// 分页查询岗位列表
func GetSysPostList(PageNum int, PageSize int, PostName, PostStatus, BeginTime, EndTime string) (sysPost []entity.SysPost, total int64) {
	curDb := Db.Table("sys_post")
	if PostName != "" {
		curDb = curDb.Where("post_name like ?", "%"+PostName+"%")
	}
	if BeginTime != "" && EndTime != "" {
		curDb = curDb.Where("`create_time` BETWEEN ? AND ?", BeginTime, EndTime)
	}
	if PostStatus != "" {
		curDb = curDb.Where("`post_status`=?", PostStatus)
	}
	curDb.Count(&total)
	curDb.Limit(PageSize).Offset(PageSize * (PageNum - 1)).Order("create_time desc").Find(&sysPost)
	return sysPost, total
}

// 岗位下拉列表
func QuerySysPostVoList() (sysPostVo []entity.SysPostVo) {
	Db.Table("sys_post").Select("id,post_name").Scan(&sysPostVo)
	return sysPostVo
}
