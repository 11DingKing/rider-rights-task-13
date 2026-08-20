# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

服务站把会话时长配置成 0 或负数后，登录接口仍然成功，却发出了立即过期的令牌，客户端随后只能不断收到未授权。请修复会话创建校验，在写入会话前拒绝非法 TTL，并保住正常时长下的登录、过期和退出撤销；测试文件不可修改。

## 含 Bug 版本

- 仓库：11DingKing/rider-rights-task-13
- 仓库地址：https://github.com/11DingKing/rider-rights-task-13.git
- parent SHA：5999557de1549ed2e05f46e5e677520e302e1704

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/rider-rights-task-13.git bug-repro
cd bug-repro
git checkout --detach 5999557de1549ed2e05f46e5e677520e302e1704
go test ./internal/auth -run "^TestSessionExpirationRejectsNonPositiveTTL$" -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/auth -run "^TestSessionExpirationRejectsNonPositiveTTL$" -count=1
--- FAIL: TestSessionExpirationRejectsNonPositiveTTL (0.00s)
    task13_test.go:12: ttl 0s was accepted
FAIL
FAIL	riderguard/internal/auth	0.038s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/auth -run "^TestSessionExpirationRejectsNonPositiveTTL$" -count=1
--- FAIL: TestSessionExpirationRejectsNonPositiveTTL (0.00s)
    task13_test.go:12: ttl 0s was accepted
FAIL
FAIL	riderguard/internal/auth	0.001s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

修复后，零值或负数会话 TTL 必须在生成和持久化令牌前返回明确错误；正数 TTL 仍应从登录时刻计算过期时间，原有解析、过期和撤销行为保持不变。定向测试、认证包测试和全量回归必须通过，不得删除、跳过或削弱测试。
