// 数据库操作
package dao

import (
	"admin-go-api/api/entity"
	"admin-go-api/common/util"
	. "admin-go-api/pkg/db"
	"time"
)

// 根据部门名称查询
func GetSysDeptByName(deptName string) (sysDept entity.SysDept) {
	Db.Where("dept_name = ?", deptName).First(&sysDept)
	return sysDept
}

// 新增部门
func CreateSysDept(sysDept entity.SysDept) bool {
	sysDeptByName := GetSysDeptByName(sysDept.DeptName)
	if sysDeptByName.ID != 0 {
		return false
	}
	//1->公司,2->中心,3->部门
	if sysDept.DeptType == 1 {
		sysDept := entity.SysDept{
			ParentId:   0,
			DeptType:   1,
			DeptName:   sysDept.DeptName,
			DeptStatus: sysDept.DeptStatus,
			CreatTime:  util.HTime{Time: time.Now()},
		}
		Db.Create(&sysDept)
		return true
	} else {
		sysDept := entity.SysDept{
			DeptStatus: sysDept.DeptStatus,
			ParentId:   sysDept.ParentId,
			DeptType:   sysDept.DeptType,
			DeptName:   sysDept.DeptName,
			CreatTime:  util.HTime{Time: time.Now()},
		}
		Db.Create(&sysDept)
		return true
	}
	return false
}

// 部门下拉列表
func QuerySysDeptVoList() (sysDeptVo []entity.SysDeptVo) {
	//.scan(&sysDeptVo) 查询所有字段，但是这里只需要id,parent_id,dept_name as label
	//.scan映射所有数据到sysDeptVo,但是.first()只会映射一条数据，所以用这个Scan
	Db.Table("sys_dept").Select("id,parent_id,dept_name as label").Scan(&sysDeptVo)
	return sysDeptVo
}

// 根据id查询部门
func GetSysDeptById(id uint) (sysDept entity.SysDept) {
	//Db.Where("id = ?", id).First(&sysDept),以下是简写
	Db.First(&sysDept, id)
	return sysDept
}

// 修改部门
func UpdateSysDept(dept entity.SysDept) (sysDept entity.SysDept) {
	Db.First(&sysDept, dept.ID)
	sysDept.ParentId = dept.ParentId
	sysDept.DeptType = dept.DeptType
	sysDept.DeptName = dept.DeptName
	sysDept.DeptStatus = dept.DeptStatus
	Db.Save(&sysDept)
	return sysDept
}

// 查询部门是否有人
func GetSysAdminDept(id uint) (sysAdmin entity.SysAdmin) {
	//根据sysAdmins是entity.SysAdmin,自动推断出需要查询的表是sys_admin
	Db.Where("dept_id = ?", id).First(&sysAdmin)
	return sysAdmin
}

// 删除部门
func DeleteSysDeptBy(dto entity.SysDeptIdDto) bool {
	sysAdmin := GetSysAdminDept(dto.Id)
	if sysAdmin.ID != 0 {
		return false
	}
	//根据&entity.SysDept{}推断出需要删除的表是sys_dept
	Db.Delete(&entity.SysDept{}, dto.Id)
	return true
}

// 查询部门列表
func GetSysDeptList(DeptName string, DeptStatus string) (sysDept []entity.SysDept) {
	db := Db.Model(&entity.SysDept{}) // ✅ 从 Model 开始，创建独立查询上下文
	if DeptName != "" {
		db = db.Where("dept_name LIKE ?", "%"+DeptName+"%") // ✅ 必须赋值！
	}
	if DeptStatus != "" {
		db = db.Where("dept_status = ?", DeptStatus) // ✅ 必须赋值！
	}

	db.Find(&sysDept)
	return sysDept
}
