// Package engine 编排 AdminX 配置型页面的执行流程。
//
// 根包只负责列表、详情、增删改、行内编辑和独立表单页的流程组合。数据源、
// 查询、表单、关联、记录投影和导出分别位于同目录子包，依赖方向保持单向：
//
//	source -> form / record / query -> relation / export -> engine
//
// 子包不得反向依赖本包，transport 也只能通过本包进入执行层。
package engine
