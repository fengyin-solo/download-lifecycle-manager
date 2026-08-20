# Bug 是什么

旧请求取消状态泄漏到新重试。

# 如何触发

提交任务后取消首个 context，再用新 context 重试同一任务。

# 错误信息

`new request inherited canceled owner`

