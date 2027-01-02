# Sun-Panel moxia custom

> **来源说明 / Attribution**
>
> 本仓库基于开源项目 [hslr-s/sun-panel](https://github.com/hslr-s/sun-panel)
> 的 **v1.3.0** 版本修改，该版本采用 MIT 许可证（见 [LICENSE](LICENSE)，
> 版权归原作者 红烧猎人 所有）。v1.3.0 是 Sun-Panel 最后一个开源版本，
> 之后的官方版本为闭源/PRO，本仓库不包含任何 PRO 代码，也不是官方发行版。
>
> This repository is a modified build of the open-source
> [hslr-s/sun-panel](https://github.com/hslr-s/sun-panel) **v1.3.0**
> release (MIT License, see [LICENSE](LICENSE); copyright remains with the
> original author). v1.3.0 was the last open-source Sun-Panel release;
> later official versions are closed-source/PRO. This repository contains
> no PRO code and is not an official release.
>
> 修改内容见 [MOXIA-CUSTOM.md](MOXIA-CUSTOM.md)。部署端口 5666，
> 离线部署见 MOXIA-CUSTOM.md 的 Fully offline deployment 一节。

---


<div align=center>

<img src="./doc/images/logo.png" width="100" height="100" />

# Sun-Panel

[[ 上游中文文档 ]](https://doc.sun-panel.top/zh_cn) |
[[ Upstream Document ]](https://doc.sun-panel.top)

Server, NAS navigation panel, Homepage, Browser homepage.
<br>
一个服务器、NAS导航面板、Homepage、浏览器首页。

</div>

<!-- <img src="./doc/images/logo.png" align="left" width="180px" height="180px"/>
<img align="left" width="0" height="192px" hspace="10"/>

# Sun-Panel
Server, NAS navigation panel, Homepage, Browser homepage.
<br>
一个服务器、NAS导航面板、Homepage、浏览器首页。 -->




![](./doc/images/icon-info-new.png)

## 本版本新增功能

- 浏览器书签 HTML 导入（文件夹变分组；同名/同域名自动合并为一张卡片，多地址成为备用链接）
- 一张卡片多个链接（镜像站场景），右键或卡片左上角按钮切换
- 获取网站图标：优先网站自身，取不到再用 DuckDuckGo/Google/Yandex/icon.horse 兜底（Bing 无公开 favicon 接口）；多个候选图标可挑选，坏图标自动过滤
- 在线图标搜索：Iconify 图标集（服务端代理预览）/ igoutu.cn+ 24 个内置常用图标
- 重复域名提醒：添加时若相同域名已有卡片，弹窗列出并可选合并为备用链接/仍然添加/取消（扩展同样提醒）
- Chrome / Firefox 书签扩展（`tools/chrome-extension`、`tools/firefox-extension`）：一键/右键把当前页同步添加到 Sun-Panel，重复域名提醒合并、检测面板页自动登录。成品下载见 [Releases](https://github.com/moxia88/sun-panel-moxia/releases)：Firefox 签名版 `.xpi`（about:addons 从文件安装），Chrome 版 zip 解压后开发者模式加载
- 标题自动获取（填地址后自动抓取网站标题/描述，也可点「获取标题」）
- 图标像素微调（±20px 居中缩放）、本地已存图标列表（点选/删除）、搜索关键词带入域名前缀/域名/标题
- **图标形状统一**：风格设置可选原始（不统一）/圆角方形/方形/圆形/超椭圆/自定义圆角（0–50% 滑杆）；非原始时透明底图标也统一底色成同形状瓷砖
- **图标取色**：风格设置可统一图标背景颜色（如白色卡片）与不透明度，文字自动黑/白；图标编辑里有字体颜色调整、「自动取色」（一键取图标主色）、「提取色板」（提取图标相近颜色点选）、「吸色管」（在屏幕上任意吸色）
- 右上角 Note 便签（多条、搜索、自动保存、置顶）
- 站内搜索下拉、多选批量删除、长按分组标题拖动排序、长标题两行截断
- **图标补全**系统应用：一键扫描没有图片图标的卡片（如 JSON 导入后只有文字图标），按网址批量自动获取网站图标补上，失败的会列出标题
- **性能优化**（2027-01-02）：SQLite WAL+复合索引、首页聚合接口（1+N 请求→2）、静态资源 gzip+长缓存、前端瘦身（dist 3.7MB→2.1MB，拼音懒加载）、Docker 多架构（amd64/arm64）；低配设备可开启 `SUN_PANEL_LOW_RESOURCE_MODE=true`。详见 [PERFORMANCE_OPTIMIZATION.md](PERFORMANCE_OPTIMIZATION.md)
- **左上角账户卡片**：登录后左上角显示头像+昵称+账号（管理员有标签），不同账户首字母配色不同一眼区分；点击打开「我的信息」可上传/填 URL/清除头像
- **链接体检**系统应用：一键并发检测所有卡片主/备用链接，死链/慢链列表（状态码、耗时）
- **重复卡片清理**（链接体检页内）：扫描同域名重复卡片，一键合并为备用链接（标签/点击数一并合并）
- 导入 JSON/HTML 成功后**自动后台补全缺失图标**，完成 toast 提示
- 站内搜索支持**拼音全拼/首字母**（如 `sp`→视频、`blbl`→哔哩哔哩），按 `/` 快速聚焦搜索框
- **常用分组**：记录卡片点击数，首页顶部显示点击最多的前 10 张（风格设置可开关）
- **标签**：编辑卡片可填标签（逗号分隔），卡片上显示，搜索可匹配，点击标签按标签筛选
- 图片清理系统应用（一键清理未使用的上传图片）
- 自定义搜索引擎
- 登录状态保存 30 天，容器重启/更新不掉线
- Docker 镜像发布到 Docker Hub `moxia88/sun-panel-moxia:latest` 和 GHCR `ghcr.io/moxia88/sun-panel-moxia:latest`，推代码自动构建

## 😎 特点

- 简洁
- 局域网内外网链接切换
- docker部署,对arm系统支持
- 上手简单，免修改代码
- 无需连接外部数据库
- 丰富图标自由搭配（文字图标+svg图标+内置三方图标库）
- 支持网页内置小窗口打开（部分网站屏蔽此功能）
- 占用资源小

## 🧊 上游文档

[上游完整文档（原作者维护，非本改版文档）](https://doc.sun-panel.top/)



## 🫓 TODO

- [x] 分组，拖拽排序
- [x] 导入导出功能
- [x] 增加访客账号
- [x] 帐号解除邮箱限制
- [x] 对上传的文件管理（针对账户增强重复利用，节省空间）
- [x] 服务器监控
- [x] 多国语言支持
- [ ] 用户自定义搜索框搜索引擎
- [ ] 搜索框样式自定义（背景颜色，文字颜色）
- [ ] docker管理器
- [ ] 计划任务



## 🖼️ 预览截图

**各种风格，自由搭配**

![](./doc/images/icon-small-new.png)
![](./doc/images/transparent-info.png)
![](./doc/images/transparent-small.png)
![](./doc/images/solid-color-info.png)
![](./doc/images/full-color-small.jpg)

**内置小窗口**

![](./doc/images/window-ssh.png)
![](./doc/images/window-xunlei.png)

## 🍜 使用运行教程

<div id="default-username"></div>

### 默认账号密码
账号：admin@sun.cc

密码：12345678

### 命令参数
|参数|说明|
|---|---|
|-h|查看命令说明|
|-config|生成配置文件（conf/conf.ini）|
|-password-reset|重置第一个用户的密码|

### 二进制文件运行

去本仓库 [Releases](https://github.com/moxia88/sun-panel-moxia/releases) 下载离线包（含 linux/amd64 二进制文件 `prebuilt/sun-panel` 和前端），解压后运行：

执行示例

```sh
./sun-panel
```

#### 重置密码

执行示例

```sh
./sun-panel -password-reset
```
输出
```
密码已经重置成功，以下是账号信息
用户名  xxx@qq.com
密码  12345678
```

### docker 运行

> 注意：`docker pull hslr/sun-panel` 拉取的是原作者的官方镜像，
> 不包含本仓库的修改功能，不要用它部署本版本。

**方式一：Docker Compose 拉取镜像（推荐，Docker Hub / GHCR 任选）**

新建目录，放入 `docker-compose.yml`：

```yaml
services:
  sun-panel:
    image: moxia88/sun-panel-moxia:latest
    # 也可以换成 ghcr.io/moxia88/sun-panel-moxia:latest
    container_name: sun-panel-moxia
    restart: unless-stopped
    logging:
      driver: json-file
      options:
        max-size: "10m"
        max-file: "3"
    ports:
      - "5666:3002"
    volumes:
      - ./conf:/app/conf
      - ./uploads:/app/uploads
      - ./database:/app/database
    environment:
      - TZ=Asia/Singapore
```

```sh
docker compose up -d
```

更新到最新版：

```sh
docker compose pull && docker compose up -d
```

**方式二：Docker Compose 本地构建**

```sh
git clone https://github.com/moxia88/sun-panel-moxia.git
cd sun-panel-moxia
docker compose up -d --build
```

**方式三：离线包部署（linux/amd64，不拉取任何镜像/依赖）**

从 [Releases](https://github.com/moxia88/sun-panel-moxia/releases)
下载离线包解压后：

```sh
docker compose -f docker-compose.offline.yml up -d --build
```

以上方式启动后打开 `http://<服务器IP>:5666`。
数据保存在 `./database`，上传/缓存的图标在 `./uploads`，配置在 `./conf`，
升级前请先备份这三个目录。

### 自编译运行

[请参考完整文档](https://doc.sun-panel.top/zh_cn/usage/compile.html)


## ❤️ 感谢

- [Roc](https://github.com/RocCheng)
- [jackloves111](https://github.com/jackloves111)
- [Rock.L](https://github.com/gitlyp)

## LICENSE
[MIT](./LICENSE)