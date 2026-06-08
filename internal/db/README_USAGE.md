package db

// ============================================
// MySQL 通用操作封装 - 使用说明
// ============================================

// 本文件提供了通用的 MySQL 数据库操作方法，支持：
// 1. 增删改查基础操作
// 2. 联表查询（LEFT JOIN, INNER JOIN, RIGHT JOIN）
// 3. 分页查询
// 4. 事务处理
// 5. 批量操作

// 快速开始：

// 1. 创建仓库实例
//    repo := db.NewDBRepository()

// 2. 创建数据
//    user := model.User{Username: "test", Email: "test@example.com", Password: "pass"}
//    err := repo.Create(&user)

// 3. 批量创建
//    users := []model.User{...}
//    err := repo.CreateBatch(users)

// 4. 查询单条
//    var user model.User
//    err := repo.Find(&user, 1)

// 5. 条件查询
//    var user model.User
//    err := repo.FindByCondition(&user, "username = ?", "test")

// 6. 列表查询（无分页）
//    var users []model.User
//    params := &QueryParams{
//        Where: []interface{}{"status = ?", 1},
//        Order: "id DESC",
//    }
//    err := repo.FindList(&users, params)

// 7. 分页查询
//    var users []model.User
//    params := &QueryParams{
//        Where: []interface{}{"status = ?", 1},
//        Order: "id DESC",
//        Pagination: &Pagination{
//            Page:     1,
//            PageSize: 10,
//        },
//    }
//    result, err := repo.FindWithPagination(&users, params)
//    fmt.Println(result.Pagination.Total)  // 总数
//    fmt.Println(result.Pagination.TotalPages)  // 总页数

// 8. 联表查询
//    type UserWithRole struct {
//        model.User
//        RoleName string `gorm:"column:role_name"`
//    }
//    var users []UserWithRole
//    params := &QueryParams{
//        Joins: []JoinConfig{
//            {
//                Type:  "LEFT JOIN",
//                Table: "roles",
//                On:    "users.role_id = roles.id",
//            },
//        },
//        Selects: "users.*, roles.name as role_name",
//        Where:   []interface{}{"users.status = ?", 1},
//        Order:   "users.id DESC",
//    }
//    err := repo.FindWithJoins(&users, params)

// 9. 联表分页查询
//    params := &QueryParams{
//        Joins: []JoinConfig{
//            {
//                Type:  "LEFT JOIN",
//                Table: "roles",
//                On:    "users.role_id = roles.id",
//            },
//        },
//        Selects: "users.*, roles.name as role_name",
//        Where:   []interface{}{"users.status = ?", 1},
//        Order:   "users.id DESC",
//        Pagination: &Pagination{
//            Page:     1,
//            PageSize: 10,
//        },
//    }
//    result, err := repo.FindWithJoinsAndPagination(&users, params)

// 10. 更新数据
//     var user model.User
//     repo.Find(&user, 1)
//     user.Nickname = "new nickname"
//     err := repo.Update(&user)

// 11. 条件更新
//     updates := map[string]interface{}{"status": 0}
//     err := repo.UpdateByCondition(&model.User{}, "id = ?", updates, 1)

// 12. 删除数据
//     err := repo.Delete(&model.User{}, 1, false)  // 软删除
//     err := repo.Delete(&model.User{}, 1, true)   // 硬删除

// 13. 事务处理
//     err := repo.Transaction(func(tx *gorm.DB) error {
//         // 操作1
//         // 操作2
//         return nil  // 返回nil提交事务，返回error回滚事务
//     })

// ============================================
// 参数说明
// ============================================

// QueryParams 查询参数：
// - Where: 查询条件，支持多种格式
//   * 字符串格式: "id = ?", args: []interface{}{1}
//   * Map格式: {"status": 1, "type": "admin"}
//   * 结构体格式: &User{Status: 1}
// - Order: 排序字符串，如 "id DESC", "created_at DESC, id ASC"
// - Joins: 联表配置数组
// - Selects: 指定查询字段，如 "id, username, email"
// - Group: 分组字段，如 "user_id"
// - Having: 分组条件，如 "COUNT(*) > 1"
// - Lock: 是否加锁查询（SELECT ... FOR UPDATE）
// - Pagination: 分页参数

// Pagination 分页参数：
// - Page: 当前页码（从1开始）
// - PageSize: 每页数量（默认10，最大100）
// - Total: 总记录数（自动计算）
// - TotalPages: 总页数（自动计算）

// JoinConfig 联表配置：
// - Type: 联表类型（"LEFT JOIN", "INNER JOIN", "RIGHT JOIN"）
// - Table: 联表表名
// - On: 关联条件，如 "users.role_id = roles.id"
// - Args: 关联条件参数

// ============================================
// 注意事项
// ============================================

// 1. MySQL 5.7 兼容性：本封装完全兼容 MySQL 5.7
// 2. 软删除：模型需要包含 DeletedAt 字段
// 3. 分页限制：每页最大100条记录
// 4. 事务：使用 Transaction 方法时，需要手动调用 tx 的方法
// 5. 联表查询：需要确保关联字段存在且类型匹配
// 6. 批量操作：CreateBatch 默认每批100条记录
