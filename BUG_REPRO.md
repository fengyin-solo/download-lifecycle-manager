# Bug 是什么

快照改名失败会提前修改版本。

# 如何触发

先以空名称调用 Rename，随后用正常名称再次 Rename 并读取快照。

# 错误信息

`rejected rename leaked revision; got 3 want 2`

