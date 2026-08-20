# Bug 是什么

池化请求对象残留租户。

# 如何触发

先处理有租户请求，紧接着处理匿名请求。

# 错误信息

`anonymous request inherited tenant-a`

