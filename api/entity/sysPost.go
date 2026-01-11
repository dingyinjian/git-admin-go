// 岗位相关结构体
package entity

import "admin-go-api/common/util"

// 岗位模型
type SysPost struct {
	ID         uint       `gorm:"column:id;comment:'主键';primary_key;NOT NULL;" json:"id,omitempty"`
	PostCode   string     `gorm:"column:post_code;varchar(64);comment:'岗位编码';NOT NULL;" json:"postCode"`
	PostName   string     `gorm:"column:post_name;varchar(50);comment:'岗位名称';NOT NULL;" json:"postName"`
	PostStatus int        `gorm:"column:post_status;default:1;comment:'状态(1->正常 2->停用)';NOT NULL;" json:"postStatus"`
	CreateTime util.HTime `gorm:"column:create_time;comment:'创建时间';NOT NULL;" json:"createTime"`
	Remark     string     `gorm:"column:remark;varchar(500);comment:'备注'" json:"remark"`
}

func (SysPost) TableName() string {
	return "sys_post"
}

// 修改状态参数
type UpdateSysPostStatusDto struct {
	Id         uint `json:"id"` //ID
	PostStatus int  //状态(1->正常 2->停用)
}

// Id参数
type SysPostIdDto struct {
	Id uint `json:"id"` //ID
}

// 删除岗位参数
type DelSysPostDto struct {
	Ids []uint //Id列表
}

// 岗位下拉列表对象模型
type SysPostVo struct {
	ID       uint   `json:"id"`
	PostName string `json:"postName"` //岗位名称
}
