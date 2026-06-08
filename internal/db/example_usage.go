package db

import (
	"fmt"
	"log"

	"gotest/internal/model"

	"gorm.io/gorm"
)

// ==================== 使用示例 ====================

// ExampleCreate 创建示例
func ExampleCreate() {
	repo := NewDBRepository()

	// 1. 创建单条记录
	user := model.User{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "hashed_password",
		Nickname: "Test User",
		Status:   1,
	}

	if err := repo.Create(&user); err != nil {
		log.Printf("创建失败: %v", err)
		return
	}
	fmt.Printf("创建成功，用户ID: %d\n", user.ID)

	// 2. 批量创建
	users := []model.User{
		{Username: "user1", Email: "user1@example.com", Password: "pass1", Status: 1},
		{Username: "user2", Email: "user2@example.com", Password: "pass2", Status: 1},
		{Username: "user3", Email: "user3@example.com", Password: "pass3", Status: 1},
	}

	if err := repo.CreateBatch(users); err != nil {
		log.Printf("批量创建失败: %v", err)
		return
	}
	fmt.Println("批量创建成功")
}

// ExampleDelete 删除示例
func ExampleDelete() {
	repo := NewDBRepository()

	// 1. 软删除（推荐）
	if err := repo.Delete(&model.User{}, 1, false); err != nil {
		log.Printf("删除失败: %v", err)
		return
	}
	fmt.Println("软删除成功")

	// 2. 硬删除
	if err := repo.Delete(&model.User{}, 2, true); err != nil {
		log.Printf("硬删除失败: %v", err)
		return
	}
	fmt.Println("硬删除成功")

	// 3. 根据条件删除
	if err := repo.DeleteByCondition(&model.User{}, "status = ?", 0); err != nil {
		log.Printf("条件删除失败: %v", err)
		return
	}
	fmt.Println("条件删除成功")

	// 4. 批量删除
	ids := []uint{3, 4, 5}
	if err := repo.DeleteBatch(&model.User{}, ids); err != nil {
		log.Printf("批量删除失败: %v", err)
		return
	}
	fmt.Println("批量删除成功")
}

// ExampleUpdate 更新示例
func ExampleUpdate() {
	repo := NewDBRepository()

	// 1. 更新单条记录（需要先查询出来）
	var user model.User
	if err := repo.Find(&user, 1); err != nil {
		log.Printf("查询失败: %v", err)
		return
	}

	user.Nickname = "Updated Nickname"
	user.Status = 1
	if err := repo.Update(&user); err != nil {
		log.Printf("更新失败: %v", err)
		return
	}
	fmt.Println("更新成功")

	// 2. 根据条件更新
	updates := map[string]interface{}{
		"status": 0,
	}
	if err := repo.UpdateByCondition(&model.User{}, "id = ?", updates, 1); err != nil {
		log.Printf("条件更新失败: %v", err)
		return
	}
	fmt.Println("条件更新成功")

	// 3. 更新单个字段
	if err := repo.UpdateColumn(&model.User{ID: 1}, "nickname", "New Nickname"); err != nil {
		log.Printf("字段更新失败: %v", err)
		return
	}
	fmt.Println("字段更新成功")

	// 4. 批量更新
	if err := repo.UpdateBatch(&model.User{}, "status = ?", map[string]interface{}{
		"status": 1,
	}, 0); err != nil {
		log.Printf("批量更新失败: %v", err)
		return
	}
	fmt.Println("批量更新成功")
}

// ExampleFind 查询示例
func ExampleFind() {
	repo := NewDBRepository()

	// 1. 根据ID查询单条
	var user model.User
	if err := repo.Find(&user, 1); err != nil {
		log.Printf("查询失败: %v", err)
		return
	}
	fmt.Printf("用户信息: %+v\n", user)

	// 2. 根据条件查询单条
	var user2 model.User
	if err := repo.FindByCondition(&user2, "username = ?", "testuser"); err != nil {
		log.Printf("条件查询失败: %v", err)
		return
	}
	fmt.Printf("用户信息: %+v\n", user2)
}

// ExampleFindList 列表查询示例
func ExampleFindList() {
	repo := NewDBRepository()

	// 1. 查询所有（无分页）
	var users []model.User
	params := &QueryParams{
		Where: []interface{}{"status = ?", 1},
		Order: "id DESC",
	}

	if err := repo.FindList(&users, params); err != nil {
		log.Printf("查询失败: %v", err)
		return
	}
	fmt.Printf("查询到 %d 条记录\n", len(users))

	// 2. 查询指定字段
	var users2 []model.User
	params2 := &QueryParams{
		Where:   []interface{}{"status = ?", 1},
		Selects: "id, username, email",
		Order:   "created_at DESC",
	}

	if err := repo.FindList(&users2, params2); err != nil {
		log.Printf("查询失败: %v", err)
		return
	}
	fmt.Printf("查询到 %d 条记录\n", len(users2))
}

// ExamplePagination 分页查询示例
func ExamplePagination() {
	repo := NewDBRepository()

	var users []model.User
	params := &QueryParams{
		Where: []interface{}{"status = ?", 1},
		Order: "id DESC",
		Pagination: &Pagination{
			Page:     1,
			PageSize: 10,
		},
	}

	result, err := repo.FindWithPagination(&users, params)
	if err != nil {
		log.Printf("分页查询失败: %v", err)
		return
	}

	fmt.Printf("总记录数: %d\n", result.Pagination.Total)
	fmt.Printf("总页数: %d\n", result.Pagination.TotalPages)
	fmt.Printf("当前页: %d\n", result.Pagination.Page)
	fmt.Printf("每页数量: %d\n", result.Pagination.PageSize)

	// 遍历结果
	if userList, ok := result.Data.([]model.User); ok {
		for _, user := range userList {
			fmt.Printf("用户: %+v\n", user)
		}
	}
}

// ExampleJoin 联表查询示例
func ExampleJoin() {
	repo := NewDBRepository()

	// 假设有一个角色表 roles，用户表 users 通过 role_id 关联
	// 需要定义一个带关联的模型或使用map

	// 1. 联表查询（无分页）
	type UserWithRole struct {
		model.User
		RoleName string `gorm:"column:role_name"`
	}

	var users []UserWithRole
	params := &QueryParams{
		Joins: []JoinConfig{
			{
				Type:  "LEFT JOIN",
				Table: "roles",
				On:    "users.role_id = roles.id",
			},
		},
		Selects: "users.*, roles.name as role_name",
		Where:   []interface{}{"users.status = ?", 1},
		Order:   "users.id DESC",
	}

	if err := repo.FindWithJoins(&users, params); err != nil {
		log.Printf("联表查询失败: %v", err)
		return
	}
	fmt.Printf("联表查询到 %d 条记录\n", len(users))

	// 2. 联表分页查询
	var users2 []UserWithRole
	params2 := &QueryParams{
		Joins: []JoinConfig{
			{
				Type:  "LEFT JOIN",
				Table: "roles",
				On:    "users.role_id = roles.id",
			},
		},
		Selects: "users.*, roles.name as role_name",
		Where:   []interface{}{"users.status = ?", 1},
		Order:   "users.id DESC",
		Pagination: &Pagination{
			Page:     1,
			PageSize: 10,
		},
	}

	result, err := repo.FindWithJoinsAndPagination(&users2, params2)
	if err != nil {
		log.Printf("联表分页查询失败: %v", err)
		return
	}

	fmt.Printf("联表查询 - 总记录数: %d\n", result.Pagination.Total)
	fmt.Printf("联表查询 - 总页数: %d\n", result.Pagination.TotalPages)
}

// ExampleComplexQuery 复杂查询示例
func ExampleComplexQuery() {
	repo := NewDBRepository()

	// 复杂条件查询 + 分页 + 排序
	var users []model.User
	params := &QueryParams{
		Where: []interface{}{
			"status = ? AND nickname LIKE ?",
			1, "%test%",
		},
		Order: "created_at DESC, id DESC",
		Pagination: &Pagination{
			Page:     1,
			PageSize: 20,
		},
	}

	result, err := repo.FindWithPagination(&users, params)
	if err != nil {
		log.Printf("复杂查询失败: %v", err)
		return
	}

	fmt.Printf("查询到 %d 条记录，总数: %d\n", len(users), result.Pagination.Total)
}

// ExampleTransaction 事务示例
func ExampleTransaction() {
	repo := NewDBRepository()

	// 使用事务进行多个操作
	err := repo.Transaction(func(tx *gorm.DB) error {
		// 操作1：创建用户
		user := model.User{
			Username: "transaction_user",
			Email:    "transaction@example.com",
			Password: "pass",
			Status:   1,
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		// 操作2：更新相关数据
		if err := tx.Model(&model.User{}).Where("id = ?", 1).Update("status", 1).Error; err != nil {
			return err
		}

		// 如果任何操作失败，整个事务会回滚
		return nil
	})

	if err != nil {
		log.Printf("事务执行失败: %v", err)
		return
	}
	fmt.Println("事务执行成功")
}

// ExampleCount 统计示例
func ExampleCount() {
	repo := NewDBRepository()

	// 统计所有用户
	total, err := repo.Count(&model.User{}, nil)
	if err != nil {
		log.Printf("统计失败: %v", err)
		return
	}
	fmt.Printf("总用户数: %d\n", total)

	// 统计符合条件的用户
	statusCount, err := repo.Count(&model.User{}, "status = ?", 1)
	if err != nil {
		log.Printf("统计失败: %v", err)
		return
	}
	fmt.Printf("正常状态用户数: %d\n", statusCount)
}

// ExampleMapResult 使用map接收查询结果
func ExampleMapResult() {
	repo := NewDBRepository()

	// 使用map接收结果（适合动态查询）
	var results []map[string]interface{}
	params := &QueryParams{
		Where:   []interface{}{"status = ?", 1},
		Selects: "id, username, email",
		Order:   "id DESC",
	}

	if err := repo.FindList(&results, params); err != nil {
		log.Printf("查询失败: %v", err)
		return
	}

	for _, result := range results {
		fmt.Printf("结果: %+v\n", result)
	}
}
