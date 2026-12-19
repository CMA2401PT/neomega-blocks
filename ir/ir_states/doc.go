// Package ir_states 提供方块状态属性文本（例如 ["age"=3,"open_bit"=false]）的
// 纯文本校验（IsValid）、规范化（IsTidy/Tidy）、遍历（KeyValueStrings/KeyValues）、
// 查找（Get）、增删改（Set/Delete/Update）、默认属性归一化（Canon）与模糊比较（FuzzyCompare）。
//
// 本包仅依赖 Go 标准库，与 blockconv、storage 和 resourcegen 完全解耦。
package ir_states
