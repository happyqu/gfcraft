// Package fields 提供 AdminX 嵌套字段容器的声明式 builder。
//
// 本包只负责生成 pageconfig 可识别的字段和容器配置，不访问数据库或 HTTP。
// 字段 builder 保持单包平铺，便于共享布局、选项和字段属性逻辑。
package fields
