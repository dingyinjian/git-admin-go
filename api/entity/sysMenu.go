package entity

import "admin-go-api/common/util"

// 菜单相关模型
type SysMenu struct {
	ID         uint       `gorm:"column:id;comment:'主键';primaryKey;NOT NULL" json:"id"`
	ParentId   uint       `gorm:"column:parent_id;comment:'父菜单id';" json:"parentId"`
	MenuName   string     `gorm:"column:menu_name;comment:'菜单名称';varchar(100)" json:"menuName"`
	Icon       string     `gorm:"column:icon;comment:'菜单图标';varchar(100)" json:"icon"`
	Value      string     `gorm:"column:value;comment:'权限值';type:varchar(100)" json:"value"`
	MenuType   uint       `gorm:"column:menu_type;comment:'菜单类型：1->目录；2->菜单；3->按钮';" json:"menuType"`
	Url        string     `gorm:"column:url;comment:'菜单URL';varchar(100)" json:"url"`
	MenuStatus uint       `gorm:"column:menu_status;comment:'启用状态；1->禁用；2->启用'" json:"menuStatus"`
	Sort       uint       `gorm:"column:sort;comment:'排序'" json:"sort"`
	CreateTime util.HTime `gorm:"column:create_time;comment:'创建时间'" json:"createTime"` // 创建时间
	Children   []SysMenu  `json:"children" gorm:"-"`
}

func (SysMenu) TableName() string {
	return "sys_menu"
}

// id参数
type SysMenuIdDto struct {
	Id int `json:"id"`
}

// SysMenuVo 对象
type SysMenuVo struct {
	ID       uint   `json:"id"`
	ParentId uint   `json:"parentId"`
	Label    string `json:"label"`
}
