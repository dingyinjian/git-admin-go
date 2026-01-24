package dao

import (
	"admin-go-api/api/entity"
	"admin-go-api/common/util"
	. "admin-go-api/pkg/db"
	"time"
)

// 根据名称查询
func GetSysRoleByName(roleName string) (sysRole entity.SysRole) {
	Db.Where("roleName=?", roleName).First(&sysRole)
	return sysRole
}

// 根据角色key查询
func GetSysRoleByKey(roleKey string) (sysRole entity.SysRole) {
	Db.Where("roleKey=?", roleKey).First(&sysRole)
	return sysRole
}

// 新增角色
func CreateSysRole(dto entity.AddSysRoleDto) bool {
	sysRoleByName := GetSysRoleByName(dto.RoleName)
	if sysRoleByName.ID > 0 {
		return false
	}
	sysRoleByKey := GetSysRoleByKey(dto.RoleKey)
	if sysRoleByKey.ID > 0 {
		return false
	}
	addSysRole := entity.SysRole{
		RoleName:    dto.RoleName,
		RoleKey:     dto.RoleKey,
		Status:      dto.Status,
		Description: dto.Description,
		CreatTime:   util.HTime{time.Now()},
	}
	tx := Db.Create(&addSysRole)
	if tx.RowsAffected > 0 {
		return true
	}
	return false
}

// 根据id获取详情
func GetSysRoleById(id uint) (sysRole entity.SysRole) {
	Db.Where("id=?", id).First(&sysRole)
	return sysRole
}

// 修改角色
func UpdateSysRole(dto entity.UpdateSysRoleDto) (sysRole entity.SysRole) {
	Db.First(&sysRole, dto.Id)
	sysRole.RoleName = dto.RoleName
	sysRole.RoleKey = dto.RoleKey
	sysRole.Status = dto.Status
	if dto.Description != "" {
		sysRole.Description = dto.Description
	}
	Db.Save(&sysRole)
	return sysRole
}

// 根据id删除角色
func DeleteSysRoleById(dto entity.SysRoleIdDto) {
	Db.Table("sys_role").Delete(&entity.SysRole{}, dto.Id)
	Db.Table("sys_role_menu").Where("role_id=?", dto.Id).Delete(&entity.SysRoleMenu{})
}

// 角色状态启用/停用
func UpdateSysRoleStatus(dto entity.UpdateSysRoleStatusDto) bool {
	var sysRole entity.SysRole
	Db.First(&sysRole, dto.Id)
	sysRole.Status = dto.Status
	tx := Db.Save(&sysRole)
	if tx.RowsAffected > 0 {
		return true
	}
	return false
}

// 分页查询角色列表
func GetSysRoleList(PageNum int, PageSize int, RoleName string, Status string, BeginTime string, EndTime string) (sysRole []entity.SysRole, count int64) {
	curDb := Db.Table("sys_role")
	if RoleName != "" {
		curDb = curDb.Where("role_name = ?", "%"+RoleName+"%")
	}
	if Status != "" {
		curDb = curDb.Where("status = ?", Status)
	}
	if BeginTime != "" && BeginTime != "" {
		curDb = curDb.Where("create_time BETWEEN ? AND ?", BeginTime, EndTime)
	}
	curDb.Count(&count)
	curDb.Limit(PageNum).Offset(PageSize * (PageNum - 1)).Find(&sysRole)
	return sysRole, count
}

// 角色下拉列表
func QuerySysRoleVoList() (sysRoleVo []entity.SysRoleVo) {
	Db.Table("sys_role").Select("id,role_name").Scan(&sysRoleVo)
	return sysRoleVo
}

// 根据角色id查询菜单id数据
func QueryRoleMenuIdList(Id int) (idVo []entity.IdVo) {
	const menuType int = 3
	Db.Table("sys_menu sm").Select("sm.id").Joins("LEFT JOIN sys_role_menu srm ON srm.menu_id = sm.id").Joins("LEFT JOIN sys_role sr ON sr.id=srm.role_id").Where("sm.menu_type = ?", menuType).Where("sr.id=?", Id).Scan(&idVo)
	return idVo
}

// 分配权限
func AssignPermissions(menu entity.RoleMenu) (err error) {
	err = Db.Table("sys_role_menu").Where("role_id=?", menu.Id).Delete(&entity.SysRoleMenu{}).Error
	if err != nil {
		return err
	}
	for _, v := range menu.MenuIds {
		var entity entity.SysRoleMenu
		entity.MenuId = v
		entity.RoleId = menu.Id
		Db.Create(&entity)
	}
	return err
}
