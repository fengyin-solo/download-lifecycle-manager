# Bug 是什么

陈旧 worker 可释放新 owner 租约。

# 如何触发

worker-a 获取后由 worker-b 接管，再由 worker-a 释放。

# 错误信息

`stale owner released active lease`

