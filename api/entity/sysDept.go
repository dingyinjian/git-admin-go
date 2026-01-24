package entity

import "admin-go-api/common/util"

type SysDept struct {
	ID         uint       `gorm:"column:id;comment:'主键';primaryKey;NOT NULL" json:"id"` // ID
	ParentId   uint       `gorm:"column:parent_id;comment:'父部门ID';NOT NULL" json:"parentId"`
	DeptType   uint       `gorm:"column:dept_type;comment:'部门类型(1->公司,2->中心,3->部门)';NOT NULL" json:"deptType"`
	DeptName   string     `gorm:"column:dept_name;varchar(30);comment:'部门名称';NOT NULL" json:"deptName"`
	DeptStatus uint       `gorm:"column:dept_status;default:1;comment:'部门状态(1->正常,2->停用)';NOT NULL" json:"deptStatus"`
	CreatTime  util.HTime `gorm:"column:creat_time;comment:'创建时间';NOT NULL" json:"creatTime"`
	//“这个字段不要被 GORM 映射到数据库表中”
	//换句话说：忽略该字段，不参与任何数据库操作（查询、插入、更新等）
	children []SysDept `json:"children" gorm:"-"`
}

func (SysDept) TableName() string {
	return "sys_dept"
}

// Id参数
type SysDeptIdDto struct {
	Id uint `json:"id"` // ID
}

// 部门名称对象
type SysDeptVo struct {
	Id       uint   `json:"id"`       // ID
	ParentId uint   `json:"parentId"` // 父部门ID
	Label    string `json:"label"`    // 部门名称
}
