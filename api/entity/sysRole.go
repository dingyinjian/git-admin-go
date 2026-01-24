package entity

import "admin-go-api/common/util"

type SysRole struct {
	ID          uint       `gorm:"column:id;primary_key;AUTO_INCREMENT;NOT NULL" json:"id"`
	RoleName    string     `gorm:"column:role_name;varchar(64);comment:'角色名';NOT NULL" json:"roleName"`
	RoleKey     string     `gorm:"column:role_key;varchar(64);comment:'权限字符';NOT NULL" json:"roleKey"`
	Status      int        `gorm:"column:status;default:1;comment:'状态:1->启用,2->禁用';NOT NULL" json:"status"`
	Description string     `gorm:"column:description;varchar(1024);comment:'<UNK>';NOT NULL" json:"description"`
	CreatTime   util.HTime `gorm:"column:create_time;NOT NULL;comment:'创建时间'" json:"createTime"`
}

// GORM 提供的一个约定方法（convention method），用于显式指定该结构体对应的数据库表名。
func (SysRole) TableName() string {
	return "sys_role"
}

// 新增参数
type AddSysRoleDto struct {
	RoleName    string
	RoleKey     string
	Status      int
	Description string
}

// Id参数
type SysRoleIdDto struct {
	Id uint `json:"id"`
}

// UpdateSysRoleDto 修改参数
type UpdateSysRoleDto struct {
	Id          uint
	RoleName    string
	RoleKey     string
	Status      int
	Description string
}

// 设置状态参数
type UpdateSysRoleStatusDto struct {
	Id     uint
	Status int
}

// 角色下拉列表
type SysRoleVo struct {
	Id       uint   `json:"id"`
	RoleName string `json:"roleName"`
}

// 当前角色的菜单权限id
type IdVo struct {
	Id int `json:"id"`
}

// RoleMenu 角色id,菜单id视图
type RoleMenu struct {
	Id      uint   `json:"id" binding:"required"`
	MenuIds []uint `json:"menuIds" binding:"required"`
}
