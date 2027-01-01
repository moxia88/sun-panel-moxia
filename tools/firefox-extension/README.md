# Sun-Panel 书签同步（Firefox 扩展）

一键把当前网页添加到自己部署的 Sun-Panel（Docker 版）。

## 安装（临时载入）
1. 下载并解压本扩展文件夹。
2. Firefox 打开 `about:debugging#/runtime/this-firefox`。
3. 点「临时载入附加组件」，选择本文件夹里的 `manifest.json`。
4. 点工具栏扩展图标，填 Sun-Panel 地址（如 `http://192.168.1.10:5666`）、账号、密码登录一次（token 保存在浏览器本地，30 天有效）。

注意：临时载入的扩展在 Firefox 重启后会消失，需重新载入；要长期安装需通过 Mozilla 签名（AMO 自行分发签名）或使用 Firefox Developer/Nightly 关闭签名校验。

## 用法
- 点扩展图标：自动带入当前页标题/地址，选分组，点「添加书签」（图标由服务器自动抓取网站自身 favicon）。
- 右键网页或链接 →「添加到 Sun-Panel」：直接加到上次选的分组，系统通知确认。

