# Sun-Panel 书签同步（Chrome 扩展）

一键把当前网页添加到自己部署的 Sun-Panel（Docker 版）。

## 安装（开发者模式）
1. 下载并解压本扩展文件夹。
2. Chrome 打开 `chrome://extensions`，右上角打开「开发者模式」。
3. 点「加载已解压的扩展程序」，选择本文件夹。
4. 点工具栏扩展图标，填 Sun-Panel 地址（如 `http://192.168.1.10:5666`）、账号、密码登录一次（token 保存在浏览器本地，30 天有效）。

## 用法
- 点扩展图标：自动带入当前页标题/地址，选分组，点「添加书签」（图标由服务器自动抓取网站自身 favicon）。
- 右键网页或链接 →「添加到 Sun-Panel」：直接加到上次选的分组，系统通知确认。

Edge / Brave 等 Chromium 浏览器同样可用（扩展页地址分别为 edge://extensions、brave://extensions）。
