package db

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Pagination 分页参数
type Pagination struct {
	Page       int   `json:"page"`        // 当前页码，从1开始
	PageSize   int   `json:"page_size"`   // 每页数量
	Total      int64 `json:"total"`       // 总记录数
	TotalPages int   `json:"total_pages"` // 总页数
}

// JoinConfig 联表查询配置
type JoinConfig struct {
	Type  string // 联表类型: "LEFT JOIN", "INNER JOIN", "RIGHT JOIN"
	Table string // 联表的表名
	On    string // 关联条件，例如: "users.role_id = roles.id"
	Args  []interface{}
}

// QueryParams 查询参数
type QueryParams struct {
	Where      []interface{}  // 条件查询，支持多种格式:
	// - string: "id = ?", args: []interface{}{1}
	// - map[string]interface{}: {"status": 1, "type": "admin"}
	// - struct: &User{Status: 1}
	Order      string         // 排序: "id DESC", "created_at DESC, id ASC"
	Joins      []JoinConfig   // 联表查询配置
	Selects    string         // 指定查询字段: "id, username, email"
	Group      string         // 分组: "user_id"
	Having     string         // 分组条件: "COUNT(*) > 1"
	Lock       bool           // 是否加锁查询
	Pagination *Pagination    // 分页参数
}

// PaginatedResult 分页查询结果
type PaginatedResult struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}

// DBRepository 通用数据库操作仓库
type DBRepository struct {
	db *gorm.DB
}

// NewDBRepository 创建新的数据库操作实例
func NewDBRepository() *DBRepository {
	return &DBRepository{
		db: GetDB(),
	}
}

// ==================== 创建操作 ====================

// Create 创建单条记录
// model: 要创建的结构体实例，例如: &User{Username: "test"}
func (r *DBRepository) Create(model interface{}) error {
	return r.db.Create(model).Error
}

// CreateBatch 批量创建记录
// models: 要创建的切片，例如: []User{{Username: "test1"}, {Username: "test2"}}
func (r *DBRepository) CreateBatch(models interface{}) error {
	if models == nil {
		return errors.New("models cannot be nil")
	}
	return r.db.CreateInBatches(models, 100).Error
}

// ==================== 删除操作 ====================

// Delete 删除记录（软删除或硬删除）
// model: 要删除的结构体实例
// id: 记录ID
// hardDelete: 是否硬删除，false为软删除（需要模型有DeletedAt字段）
func (r *DBRepository) Delete(model interface{}, id uint, hardDelete bool) error {
	if hardDelete {
		return r.db.Unscoped().Delete(model, id).Error
	}
	return r.db.Delete(model, id).Error
}

// DeleteByCondition 根据条件删除记录
// model: 模型实例
// condition: 删除条件，支持字符串、map或结构体
// args: 条件参数
func (r *DBRepository) DeleteByCondition(model interface{}, condition interface{}, args ...interface{}) error {
	return r.db.Where(condition, args...).Delete(model).Error
}

// DeleteBatch 批量删除
// model: 模型实例
// ids: ID列表
func (r *DBRepository) DeleteBatch(model interface{}, ids []uint) error {
	return r.db.Where("id IN ?", ids).Delete(model).Error
}

// ==================== 更新操作 ====================

// Update 更新单条记录
// model: 要更新的结构体实例（需要包含ID）
func (r *DBRepository) Update(model interface{}) error {
	return r.db.Save(model).Error
}

// UpdateByCondition 根据条件更新
// model: 模型实例
// condition: 更新条件
// updates: 更新的字段（map或struct）
func (r *DBRepository) UpdateByCondition(model interface{}, condition interface{}, updates interface{}, args ...interface{}) error {
	return r.db.Model(model).Where(condition, args...).Updates(updates).Error
}

// UpdateColumn 更新单个字段
// model: 模型实例
// column: 字段名
// value: 新值
func (r *DBRepository) UpdateColumn(model interface{}, column string, value interface{}) error {
	return r.db.Model(model).Update(column, value).Error
}

// UpdateBatch 批量更新
// model: 模型实例
// condition: 更新条件
// updates: 更新的字段
func (r *DBRepository) UpdateBatch(model interface{}, condition interface{}, updates interface{}, args ...interface{}) error {
	return r.db.Model(model).Where(condition, args...).Updates(updates).Error
}

// UpdateBatchWithTransaction 带事务的批量更新
func (r *DBRepository) UpdateBatchWithTransaction(updates map[string]interface{}) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for table, data := range updates {
			if err := tx.Table(table).Updates(data).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ==================== 查询操作 ====================

// Find 查询单条记录
// model: 要查询的模型
// id: 记录ID
func (r *DBRepository) Find(model interface{}, id uint) error {
	return r.db.First(model, id).Error
}

// FindByCondition 根据条件查询单条记录
func (r *DBRepository) FindByCondition(model interface{}, condition interface{}, args ...interface{}) error {
	return r.db.Where(condition, args...).First(model).Error
}

// FindList 查询列表（无分页）
// models: 要查询的切片
// params: 查询参数
func (r *DBRepository) FindList(models interface{}, params *QueryParams) error {
	query := r.buildQuery(params)
	return query.Find(models).Error
}

// FindWithPagination 分页查询
// models: 要查询的切片
// params: 查询参数（必须包含Pagination）
func (r *DBRepository) FindWithPagination(models interface{}, params *QueryParams) (*PaginatedResult, error) {
	if params.Pagination == nil {
		return nil, errors.New("pagination params are required")
	}

	// 设置默认分页参数
	if params.Pagination.Page < 1 {
		params.Pagination.Page = 1
	}
	if params.Pagination.PageSize < 1 {
		params.Pagination.PageSize = 10
	}
	if params.Pagination.PageSize > 100 {
		params.Pagination.PageSize = 100 // 限制最大每页数量
	}

	// 查询总数
	totalQuery := r.db.Model(models)
	totalQuery = r.applyWhere(totalQuery, params.Where)

	var total int64
	if err := totalQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	// 计算总页数
	totalPages := int(total) / params.Pagination.PageSize
	if int(total)%params.Pagination.PageSize > 0 {
		totalPages++
	}

	params.Pagination.Total = total
	params.Pagination.TotalPages = totalPages

	// 查询数据
	query := r.buildQuery(params)
	offset := (params.Pagination.Page - 1) * params.Pagination.PageSize
	query = query.Offset(offset).Limit(params.Pagination.PageSize)

	if err := query.Find(models).Error; err != nil {
		return nil, err
	}

	return &PaginatedResult{
		Data:       models,
		Pagination: *params.Pagination,
	}, nil
}

// FindWithJoins 联表查询
// models: 要查询的切片
// params: 查询参数（必须包含Joins配置）
func (r *DBRepository) FindWithJoins(models interface{}, params *QueryParams) error {
	if len(params.Joins) == 0 {
		return errors.New("joins config is required")
	}

	query := r.db
	// 应用联表查询
	for _, join := range params.Joins {
		if len(join.Args) > 0 {
			query = query.Joins(join.Type+" "+join.Table+" ON "+join.On, join.Args...)
		} else {
			query = query.Joins(join.Type + " " + join.Table + " ON " + join.On)
		}
	}

	// 应用其他查询条件
	query = r.applyWhere(query, params.Where)

	if params.Order != "" {
		query = query.Order(params.Order)
	}

	if params.Selects != "" {
		query = query.Select(params.Selects)
	}

	if params.Group != "" {
		query = query.Group(params.Group)
	}

	if params.Having != "" {
		query = query.Having(params.Having)
	}

	if params.Lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}

	return query.Find(models).Error
}

// FindWithJoinsAndPagination 联表分页查询
func (r *DBRepository) FindWithJoinsAndPagination(models interface{}, params *QueryParams) (*PaginatedResult, error) {
	if params.Pagination == nil {
		return nil, errors.New("pagination params are required")
	}
	if len(params.Joins) == 0 {
		return nil, errors.New("joins config is required")
	}

	// 设置默认分页参数
	if params.Pagination.Page < 1 {
		params.Pagination.Page = 1
	}
	if params.Pagination.PageSize < 1 {
		params.Pagination.PageSize = 10
	}
	if params.Pagination.PageSize > 100 {
		params.Pagination.PageSize = 100
	}

	// 构建基础查询
	baseQuery := r.db.Model(models)

	// 应用联表查询
	for _, join := range params.Joins {
		if len(join.Args) > 0 {
			baseQuery = baseQuery.Joins(join.Type+" "+join.Table+" ON "+join.On, join.Args...)
		} else {
			baseQuery = baseQuery.Joins(join.Type + " " + join.Table + " ON " + join.On)
		}
	}

	// 应用条件
	baseQuery = r.applyWhere(baseQuery, params.Where)

	// 查询总数
	var total int64
	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	// 计算总页数
	totalPages := int(total) / params.Pagination.PageSize
	if int(total)%params.Pagination.PageSize > 0 {
		totalPages++
	}

	params.Pagination.Total = total
	params.Pagination.TotalPages = totalPages

	// 构建查询
	query := r.db
	for _, join := range params.Joins {
		if len(join.Args) > 0 {
			query = query.Joins(join.Type+" "+join.Table+" ON "+join.On, join.Args...)
		} else {
			query = query.Joins(join.Type + " " + join.Table + " ON " + join.On)
		}
	}

	query = r.applyWhere(query, params.Where)

	if params.Order != "" {
		query = query.Order(params.Order)
	}

	if params.Selects != "" {
		query = query.Select(params.Selects)
	}

	if params.Group != "" {
		query = query.Group(params.Group)
	}

	if params.Having != "" {
		query = query.Having(params.Having)
	}

	if params.Lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}

	// 应用分页
	offset := (params.Pagination.Page - 1) * params.Pagination.PageSize
	query = query.Offset(offset).Limit(params.Pagination.PageSize)

	if err := query.Find(models).Error; err != nil {
		return nil, err
	}

	return &PaginatedResult{
		Data:       models,
		Pagination: *params.Pagination,
	}, nil
}

// Count 统计数量
func (r *DBRepository) Count(model interface{}, condition interface{}, args ...interface{}) (int64, error) {
	var total int64
	query := r.db.Model(model)
	if condition != nil {
		query = query.Where(condition, args...)
	}
	err := query.Count(&total).Error
	return total, err
}

// ==================== 事务操作 ====================

// Transaction 执行事务
func (r *DBRepository) Transaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// ==================== 辅助方法 ====================

// buildQuery 构建查询
func (r *DBRepository) buildQuery(params *QueryParams) *gorm.DB {
	query := r.db

	if params == nil {
		return query
	}

	// 应用联表查询
	if len(params.Joins) > 0 {
		for _, join := range params.Joins {
			if len(join.Args) > 0 {
				query = query.Joins(join.Type+" "+join.Table+" ON "+join.On, join.Args...)
			} else {
				query = query.Joins(join.Type + " " + join.Table + " ON " + join.On)
			}
		}
	}

	// 应用条件
	query = r.applyWhere(query, params.Where)

	// 应用排序
	if params.Order != "" {
		query = query.Order(params.Order)
	}

	// 应用字段选择
	if params.Selects != "" {
		query = query.Select(params.Selects)
	}

	// 应用分组
	if params.Group != "" {
		query = query.Group(params.Group)
	}

	// 应用Having
	if params.Having != "" {
		query = query.Having(params.Having)
	}

	// 应用锁
	if params.Lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}

	return query
}

// applyWhere 应用Where条件
func (r *DBRepository) applyWhere(query *gorm.DB, where []interface{}) *gorm.DB {
	if len(where) == 0 {
		return query
	}

	condition := where[0]
	var args []interface{}
	if len(where) > 1 {
		args = where[1:]
	}

	return query.Where(condition, args...)
}
