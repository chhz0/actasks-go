package taskiq

import "context"

type Receiver struct {
	broker       Broker       // 关联的Broker实例，用于接收消息和存储结果
	executor     any          // 执行器，用于运行同步任务
	maxAcTasks   int          // 最大并发任务数量
	maxPreFetch  int          // 最大预接收消息数量
	ackType      string       // 消息确认策略(receiced/executed/saved)
	validator    func() error // 验证器，用于验证函数签名是否匹配
	maxTasksExec int          // 最多执行的任务数量
}

// Listen 是Receiver的入口，执行 “监听-执行”循环，核心逻辑：
// 初始化 broker.startup()
// 创建 异步队列 queue 作为消息缓冲区，协调消息预取和执行
// 启动子任务 prefetch() 和 run()
func (r *Receiver) Listen() error {

	return nil
}

// preFetch 提前从broker中拉取消息并缓存到本地队列，减少任务执行时等到消息传输
func (r *Receiver) preFetch() {
	_, _ = r.broker.Listen(context.Background())
}

// run 从本地队列中获取到预取的消息，并发执行任务
func (r *Receiver) run() {}

// callback 是单挑消息的核心处理逻辑，串联解析、中间件、执行、结果存储和消息确认，核心逻辑：
// 消息解析 - 反序列化消息，获取任务元信息
// 任务查找 - 查找任务对应的执行函数
// 预执行中间件 - 执行中间件(日志/任务过滤等)
// 执行任务 - 执行任务并获取结果
// 执行后中间件 - 执行中间件(处理结果/脱敏信息等)
// 存储结果 - 执行结果持久化
// 保持后中间件 - 执行中间件(结果通知等)
// 消息确认 - 消息确认根据 ack_type 的策略确定在何时执行
func (r *Receiver) callback() {}
