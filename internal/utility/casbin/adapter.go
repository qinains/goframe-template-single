package casbin

import (
	"context"
	"errors"
	"fmt"

	"github.com/casbin/casbin/v2/model"
	"github.com/casbin/casbin/v2/persist"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

var (
	ErrInvalidDatabaseLink = errors.New("invalid database link")
)

type (
	// Adapter Casbin数据库适配器
	adapter struct {
		db    gdb.DB
		table string
	}

	policyRule struct {
		Ptype string `json:"ptype"`
		V0    string `json:"v0"`
		V1    string `json:"v1"`
		V2    string `json:"v2"`
		V3    string `json:"v3"`
		V4    string `json:"v4"`
		V5    string `json:"v5"`
	}
)

// NewAdapter 创建Casbin适配器
func NewAdapter(db gdb.DB, table string) (*adapter, error) {
	if db == nil {
		return nil, errors.New("database instance is nil")
	}
	if table == "" {
		table = "casbin"
	}
	return &adapter{
		db:    db,
		table: table,
	}, nil
}

// LoadPolicy 从数据库加载所有策略规则
func (a *adapter) LoadPolicy(casbinModel model.Model) error {
	var rules []policyRule
	err := a.db.Model(a.table).Scan(&rules)
	if err != nil {
		return err
	}

	for _, rule := range rules {
		a.loadPolicyLine(rule, casbinModel)
	}

	return nil
}

// SavePolicy 将所有策略规则保存到数据库
func (a *adapter) SavePolicy(casbinModel model.Model) error {
	// 先清空表
	_, err := a.db.Exec(context.Background(), fmt.Sprintf("DELETE FROM %s", a.table))
	if err != nil {
		return err
	}

	// 收集所有策略
	var policyRules []policyRule

	// p策略
	for ptype, ast := range casbinModel["p"] {
		for _, rule := range ast.Policy {
			policyRules = append(policyRules, a.buildPolicyRule(ptype, rule))
		}
	}

	// g策略
	for ptype, ast := range casbinModel["g"] {
		for _, rule := range ast.Policy {
			policyRules = append(policyRules, a.buildPolicyRule(ptype, rule))
		}
	}

	// 批量插入
	if len(policyRules) > 0 {
		_, err = a.db.Model(a.table).Insert(policyRules)
		if err != nil {
			return err
		}
	}

	return nil
}

// AddPolicy 添加策略规则
func (a *adapter) AddPolicy(sec string, ptype string, rule []string) error {
	policyRule := a.buildPolicyRule(ptype, rule)
	_, err := a.db.Model(a.table).Insert(policyRule)
	return err
}

// AddPolicies 批量添加策略规则
func (a *adapter) AddPolicies(sec string, ptype string, rules [][]string) error {
	if len(rules) == 0 {
		return nil
	}

	var policyRules []policyRule
	for _, rule := range rules {
		policyRules = append(policyRules, a.buildPolicyRule(ptype, rule))
	}

	_, err := a.db.Model(a.table).Insert(policyRules)
	return err
}

// RemovePolicy 删除策略规则
func (a *adapter) RemovePolicy(sec string, ptype string, rule []string) error {
	policyRule := a.buildPolicyRule(ptype, rule)
	return a.deletePolicyRule(policyRule)
}

// RemoveFilteredPolicy 根据过滤条件删除策略规则
func (a *adapter) RemoveFilteredPolicy(sec string, ptype string, fieldIndex int, fieldValues ...string) error {
	rule := policyRule{Ptype: ptype}

	// 根据fieldIndex设置字段值
	if fieldIndex <= 0 && len(fieldValues) > 0-fieldIndex {
		rule.V0 = fieldValues[0-fieldIndex]
	}
	if fieldIndex <= 1 && len(fieldValues) > 1-fieldIndex {
		rule.V1 = fieldValues[1-fieldIndex]
	}
	if fieldIndex <= 2 && len(fieldValues) > 2-fieldIndex {
		rule.V2 = fieldValues[2-fieldIndex]
	}
	if fieldIndex <= 3 && len(fieldValues) > 3-fieldIndex {
		rule.V3 = fieldValues[3-fieldIndex]
	}
	if fieldIndex <= 4 && len(fieldValues) > 4-fieldIndex {
		rule.V4 = fieldValues[4-fieldIndex]
	}
	if fieldIndex <= 5 && len(fieldValues) > 5-fieldIndex {
		rule.V5 = fieldValues[5-fieldIndex]
	}

	return a.deletePolicyRule(rule)
}

// RemovePolicies 批量删除策略规则
func (a *adapter) RemovePolicies(sec string, ptype string, rules [][]string) error {
	if len(rules) == 0 {
		return nil
	}

	// 构建删除条件
	m := a.db.Model(a.table).Where("ptype", ptype)
	for i, rule := range rules {
		if i == 0 {
			if len(rule) > 0 {
				m = m.Where("v0", rule[0])
			}
			if len(rule) > 1 {
				m = m.Where("v1", rule[1])
			}
			if len(rule) > 2 {
				m = m.Where("v2", rule[2])
			}
			if len(rule) > 3 {
				m = m.Where("v3", rule[3])
			}
			if len(rule) > 4 {
				m = m.Where("v4", rule[4])
			}
			if len(rule) > 5 {
				m = m.Where("v5", rule[5])
			}
		} else {
			// 使用OR连接其他条件
			whereMap := make(g.Map)
			if len(rule) > 0 {
				whereMap["v0"] = rule[0]
			}
			if len(rule) > 1 {
				whereMap["v1"] = rule[1]
			}
			if len(rule) > 2 {
				whereMap["v2"] = rule[2]
			}
			if len(rule) > 3 {
				whereMap["v3"] = rule[3]
			}
			if len(rule) > 4 {
				whereMap["v4"] = rule[4]
			}
			if len(rule) > 5 {
				whereMap["v5"] = rule[5]
			}
			m = m.WhereOr(whereMap)
		}
	}

	_, err := m.Delete()
	return err
}

// UpdatePolicy 更新策略规则
func (a *adapter) UpdatePolicy(sec string, ptype string, oldRule, newRule []string) error {
	oldPolicyRule := a.buildPolicyRule(ptype, oldRule)
	newPolicyRule := a.buildPolicyRule(ptype, newRule)

	_, err := a.db.Model(a.table).Update(newPolicyRule, oldPolicyRule)
	return err
}

// UpdatePolicies 批量更新策略规则
func (a *adapter) UpdatePolicies(sec string, ptype string, oldRules, newRules [][]string) error {
	if len(oldRules) == 0 || len(newRules) == 0 {
		return nil
	}

	return a.db.Transaction(context.Background(), func(ctx context.Context, tx gdb.TX) error {
		for i := 0; i < len(oldRules) && i < len(newRules); i++ {
			oldPolicyRule := a.buildPolicyRule(ptype, oldRules[i])
			newPolicyRule := a.buildPolicyRule(ptype, newRules[i])

			_, err := tx.Model(a.table).Update(newPolicyRule, oldPolicyRule)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

// loadPolicyLine 加载策略行
func (a *adapter) loadPolicyLine(rule policyRule, casbinModel model.Model) {
	lineText := rule.Ptype

	if rule.V0 != "" {
		lineText += ", " + rule.V0
	}
	if rule.V1 != "" {
		lineText += ", " + rule.V1
	}
	if rule.V2 != "" {
		lineText += ", " + rule.V2
	}
	if rule.V3 != "" {
		lineText += ", " + rule.V3
	}
	if rule.V4 != "" {
		lineText += ", " + rule.V4
	}
	if rule.V5 != "" {
		lineText += ", " + rule.V5
	}

	if err := persist.LoadPolicyLine(lineText, casbinModel); err != nil {
		g.Log().Errorf(gctx.New(), "Failed to load policy line: %v", err)
	}
}

// buildPolicyRule 构建策略规则
func (a *adapter) buildPolicyRule(ptype string, rule []string) policyRule {
	policyRule := policyRule{Ptype: ptype}

	if len(rule) > 0 {
		policyRule.V0 = rule[0]
	}
	if len(rule) > 1 {
		policyRule.V1 = rule[1]
	}
	if len(rule) > 2 {
		policyRule.V2 = rule[2]
	}
	if len(rule) > 3 {
		policyRule.V3 = rule[3]
	}
	if len(rule) > 4 {
		policyRule.V4 = rule[4]
	}
	if len(rule) > 5 {
		policyRule.V5 = rule[5]
	}

	return policyRule
}

// deletePolicyRule 删除策略规则
func (a *adapter) deletePolicyRule(rule policyRule) error {
	whereMap := make(g.Map)
	whereMap["ptype"] = rule.Ptype

	if rule.V0 != "" {
		whereMap["v0"] = rule.V0
	}
	if rule.V1 != "" {
		whereMap["v1"] = rule.V1
	}
	if rule.V2 != "" {
		whereMap["v2"] = rule.V2
	}
	if rule.V3 != "" {
		whereMap["v3"] = rule.V3
	}
	if rule.V4 != "" {
		whereMap["v4"] = rule.V4
	}
	if rule.V5 != "" {
		whereMap["v5"] = rule.V5
	}

	_, err := a.db.Model(a.table).Delete(whereMap)
	return err
}
