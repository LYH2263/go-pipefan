// Package pipefan 提供流式管道扇出：记录经 Stage（过滤/映射/批处理）
// 处理后由 Fanout 分发到多个 Sink。
//
// 能力概览：
//   - Push / PushContext：串行 Stage 后扇出
//   - Snapshot / ApplyDefinition：管线定义导出与热更新（持久化失败不留下半应用状态）
//   - Close：先 Flush 批缓冲，再关闭 Sink；之后 Push 返回 ErrClosed
//   - Sink 失败策略：fail-fast / continue
//
// 载荷在 Push 入口深拷贝，调用方事后修改不会污染在途记录。
package pipefan
