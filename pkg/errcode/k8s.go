// Package errcode —— K8s 域错误码（前缀 K8S，与底座 SYS 并列）。
//
// 错误码规范：7 位 = [3 位大写前缀][4 位数字]，业务 0001-8999。
// 中文文案沿用 k8smanager@1b6a1d82 的原文，不重新措辞（B 层等价判据）。
package errcode

// K8sPrefix 是本能力中心在 O-ARC 前缀分配表中的标识。
const K8sPrefix = "K8S"

const (
	ErrK8sParam     ErrCode = K8sPrefix + "1001" // 参数错误
	ErrK8sNotFound  ErrCode = K8sPrefix + "1002" // 对象不存在
	ErrK8sDuplicate ErrCode = K8sPrefix + "1003" // 唯一性冲突
	ErrK8sState     ErrCode = K8sPrefix + "1004" // 状态不允许
)

// K8sAllCodes 供 AllCodes 汇总，新增码必须登记在这里。
func K8sAllCodes() []NamedCode {
	return []NamedCode{
		{ErrK8sParam, "K8s 域参数错误"},
		{ErrK8sNotFound, "K8s 域对象不存在"},
		{ErrK8sDuplicate, "K8s 域唯一性冲突"},
		{ErrK8sState, "K8s 域状态不允许"},
	}
}
