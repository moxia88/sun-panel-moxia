# Sun-Panel Moxia 性能优化报告

日期：2027-01-02。范围：Go 后端、SQLite、图标/图片、Vue 前端、Docker/CI。
原则：不删功能、不改 UI 交互、不破坏数据库/API/扩展/配置/Docker 兼容、不引入外部服务。
所有数据为本地实测（1000 条书签、20 个分组的临时库），未测项明确标注。

## 一、原有性能问题（有代码证据）

### 后端 / SQLite
1. SQLite 裸 DSN：journal=delete、synchronous=FULL（每次提交 fsync）、busy_timeout=0（写冲突直接报 `database is locked`）、连接池不限；GORM 未开 PrepareStmt、单行写包默认事务。`service/initialize/database/connect.go`
2. 核心表缺索引：`item_icon(user_id, item_icon_group_id, sort)`、`item_icon_group(user_id, sort)`、`file(user_id)`、`user(token)`、`module_config(user_id, name)`、`system_setting(config_name)` 均无索引，首页每组一次全表扫描（EXPLAIN 实测走 deleted_at 索引+临时 B 树）。
3. 首页加载 1+N 请求：先拉分组再逐组拉书签，任意编辑后全量重拉。`src/views/home/index.vue`
4. 分组列表纯读操作包在写事务里，且默认组创建时把全部图标 UPDATE 一遍。
5. 访客模式每请求查库取公开用户；登录 token 缓存仅 1 分钟，每分钟回源全表扫 token。
6. 系统监控缓存 3 秒、CPU 采样阻塞 1 秒且无防击穿；监控缓存无清理间隔（条目永不回收）。
7. 图标搜索缓存 `sync.Map` 只增不减（Iconify 条目含 64 张 base64 预览）、失败不缓存；每次搜索新建 Transport 且无 IdleConnTimeout，空闲连接泄漏。
8. favicon 候选探测无上限、无并发限制；取色接口本地文件无上限读入、图片无像素上限（解压炸弹风险）、ICO 尺寸未校验。
9. 图片清理 `strings.Contains(joined, 文件名)` 对每个候选全量扫描，O(候选×引用) 平方级；文件列表 Find 后再 Count 多查一次。
10. SaveSort/FillMissingIcons 逐行 UPDATE（每行一个事务）；批量导入单条多 VALUES INSERT，约两千条即超 SQLite 变量上限；上传无大小限制、临时文件不清理。
11. 静态资源无 gzip、无 Cache-Control；gin Logger 每请求一条同步日志（含每个图标）；HTTP Server 无超时。
12. 运行日志双写无轮转，无限增长；validator 每请求重建。

### 前端
1. 未使用的 Result 组件把 markdown-it + KaTeX（59 个字体 1.07MB）+ highlight.js 全量打进首页 chunk；全局 CSS 同步引入 katex/highlight/github-markdown。
2. moment 全量（含 locale）只为两处格式化；crypto-js 加密存储路径无人使用却进包；拼音库 303KB 静态进首页。
3. EditItem/AppStarter/NotePanel 低频面板静态进首页 chunk。
4. 配置云端返回即整对象替换，全部图标重渲染；moduleConfig 无缓存/去重。
5. 千级书签全量 DOM、无 content-visibility、key=index、多选 includes 线性查找、右键菜单每次渲染重组装。
6. 搜索每按键全量扫描无防抖；拼音缓存满 2000 整表清空。
7. Style 设置深 watch 每秒写 localStorage + POST 全量配置 + toast；watch 绑旧对象，配置替换后可能失效。
8. 时钟隐藏秒仍每秒更新；监控每卡独立轮询、隐藏页不停、无防重叠。
9. vite terserOptions 未生效（默认 esbuild），console 进生产包；无 vendor 分包，发版全量失效。
10. 设置应用切换重挂载、重复扫描请求；构建脚本 add-version 与 Vite 并行竞态、.env 空行累积。

### Docker / CI
1. 二进制未 strip/trimpath；apk 层在 COPY 后、gcc 安装在 COPY 源码后、前端 `COPY .` 全量，缓存命中差。
2. `.dockerignore` 未排除用户数据（conf/uploads/database）与 doc/tools/dist。
3. 运行镜像 alpine:latest 浮动，与构建 3.18 不一致；su-exec 已装未用。
4. CI 只产 AMD64，ARM 设备无镜像；本地 workflow 缺 concurrency（远端已有，已同步）。

## 二、本次实际修改

### 后端
- SQLite：WAL + synchronous=NORMAL（断电可丢最近事务、不损坏库；未用 OFF）+ busy_timeout=5000 + cache_size + txlock=immediate；连接池上限 4（低资源 2）；GORM PrepareStmt + SkipDefaultTransaction。
- 复合索引（AutoMigrate 自动创建，可重复执行）：item_icon(user_id, item_icon_group_id, sort)、item_icon_group(user_id, sort)、file(user_id)、user(token)、module_config(user_id, name)、system_setting(config_name)。均为普通索引，未加唯一约束，避免存量重复行导致迁移失败。
- 新增聚合接口 `POST /panel/itemIcon/getListAll`（旧 getListByGroupId 保留，扩展兼容）；前端首页改为分组+全部书签 2 请求，带序号防竞态。
- 分组列表去读事务；默认组只归拢无分组图标。
- 公开用户 60 秒缓存；token 缓存 1 分钟→30 分钟。
- 监控缓存 3→5 秒、CPU 采样互斥防击穿、缓存加清理间隔、去掉热路径 Debug 日志。
- 图标搜索缓存改有界 LRU（128 条，低资源 32）+ 失败负缓存 60 秒；Transport/Client 全局单例复用（igoutu/Iconify/链接体检）；链接体检与图标补全改固定 worker pool（低资源减半并发）；favicon 候选探测上限 12、并发 6。
- 取色：本地读入限 2MB、解码前像素上限（4096 边长/16MP）、ICO 尺寸上限 1024。
- 图片清理引用集合查表（线性）；文件列表去掉重复 Count；SaveSort 单条 CASE 批量更新；图标补全更新收进单事务；批量导入 CreateInBatches(200)+单事务、响应只回数量；上传限单文件 20MB、总 32/64MB、临时文件 RemoveAll。
- 静态资源：gzip 中间件（文本类，BestSpeed，sync.Pool；图片/字体/上传不压）、/assets immutable 一年、/uploads 30 天、index no-cache；日志只记 API；HTTP Server ReadHeader/Idle 超时。自写静态 handler 修复 gin Static 预设 404 与 gzip 叠加的状态码问题。
- 日志轮转 5MB×3；validator 单例。

### 前端
- 删除未使用的 Result 组件及 markdown-it/KaTeX/highlight.js 依赖与全局 CSS；moment 改原生格式化并移除依赖；删除无人使用的加密存储路径；拼音库懒加载（首次聚焦搜索框才下载，加载前子串匹配兜底）；EditItem/AppStarter/NotePanel 异步组件。
- vendor 分包（vue/naive/pinyin 独立 chunk，跨版本缓存）；esbuild drop console.log/info/debug。
- 配置相同跳过替换；moduleConfig 30 秒缓存+在途去重，保存失效。
- 分组 content-visibility:auto；卡片 key=item.id；多选 Set 查找；右键菜单 computed。
- 搜索输入 100ms 防抖；拼音缓存 LRU 4000。
- Style 保存 trailing 防抖 800ms、卸载 flush、去掉成功 toast、watch 跟随对象替换。
- 时钟隐藏秒按分钟对齐、隐藏页暂停；监控隐藏跳过+防重叠。
- 设置应用 KeepAlive 缓存（max 6），切换不重复扫描。
- 图片补 loading=lazy/decoding=async；构建脚本顺序化、修复 .env 空行、add-version 去 moment。

### Docker / CI
- Dockerfile：前端阶段 BUILDPLATFORM（多架构不模拟 Node）、pnpm store 与 Go build/module cache mount、工具链/apk 层前移、前端只 COPY 必需文件、二进制 -trimpath -s -w、运行 Alpine 固定 3.18、去掉 su-exec、COPY --chmod。
- .dockerignore 排除 conf/uploads/database/runtime/doc/tools/dist/package-lock 等（prebuilt 保留，离线镜像需要）。
- CI：同步 concurrency 防旧构建覆盖 latest；新增 QEMU + linux/amd64,linux/arm64 多架构发布。

### 低资源模式
`SUN_PANEL_LOW_RESOURCE_MODE=true`（默认关，compose environment 里加一行，重启生效，随时去掉恢复）：
- SQLite 页缓存 8MB→2MB、连接池 4→2；
- 图标补全并发 8→4、链接体检 16→8；
- 图标搜索缓存 128→32 条。
不删任何功能。低配 NAS/软路由推荐开启；普通服务器保持默认。

## 三、修改前后实测对比（1000 书签 / 20 分组，本地）

| 指标 | 优化前 | 优化后 |
|---|---|---|
| 首页书签请求数 | 21（1+20 组） | 2（分组+聚合） |
| 首页书签数据体积 | 756KB 未压缩 | 755KB → gzip 21KB |
| 聚合接口 avg/p95 | 逐组串行 avg 58.9ms | getListAll avg 26.3ms / p95 36.4ms；gzip avg 25.3ms |
| 分组列表 avg | 1.6ms | 1.1ms |
| 写事务 recordClick×200 | 251ms | 183ms |
| 前端 dist 总体积 | 3.7MB（127 文件） | 2.1MB（67 文件） |
| 首页首屏 JS | 入口 589KB+首页 1040KB（gzip 约 549KB） | vendor-vue 168KB+vendor-naive 774KB+首页约 117KB（gzip 约 307KB，拼音 314KB 懒加载不计入首屏） |
| 静态资源缓存 | 无 | /assets immutable 一年，二次打开不回源 |
| 空闲 RSS | 约 33MB | 约 33MB（启动后）；1000 卡加载后约 50MB |
| 查询计划 | deleted_at 索引+临时 B 树 | 复合索引 user_id+group_id |
| journal 模式 | delete / FULL | WAL / NORMAL |

未测试：Docker 镜像本地构建（本机无 Docker，靠 CI 构建验证）、ARM64 实机运行、10000 书签规模、多用户并发压测、长时间运行（仅短时采样）、pprof。镜像体积以 CI 产出为准，未编造。

## 四、数据库兼容性
- 旧库直接可用：WAL 在首次打开时自动转换，会生成 `-wal`/`-shm` 文件；备份/拷贝数据库时请连同这两个文件一起，或停容器后拷贝。索引由 AutoMigrate 自动添加，重复启动无副作用。
- 未改表结构、未删数据、未改软删除语义（见未完成项）。
- API 只新增 getListAll，旧接口保留；扩展不受影响。addMultiple 响应由全量回显改为 `{count}`，前端不依赖回显内容。

## 五、Docker 部署（不变）
```yaml
services:
  sun-panel:
    image: moxia88/sun-panel-moxia:latest
    container_name: sun-panel-moxia
    ports:
      - "5666:3002"
    volumes:
      - ./conf:/app/conf
      - ./uploads:/app/uploads
      - ./database:/app/database
    environment:
      - TZ=Asia/Singapore
      # 低配设备可选：
      # - SUN_PANEL_LOW_RESOURCE_MODE=true
    restart: unless-stopped
```
更新：`docker compose pull && docker compose up -d`。数据目录不变。

## 六、测试结果
- Go：`go vet ./...` 通过；`go test ./...` 通过；siteFavicon/sucaiIcons race 通过。
- 前端：type-check + 生产构建通过（33s）。
- 冒烟：新二进制静态链接确认；登录、1000 卡首页渲染、聚合接口、gzip 状态码/缓存头、缺失文件 404 均实测；Playwright 截图确认首页与常用区正常。
- 发现并修复：gzip+gin Static 状态码 404、KeepAlive 模板相邻、异步组件 import 位置、拼音懒加载兜底。

## 七、未完成 / 潜在风险
- 软删除记录只增不减：改物理删除不可恢复，需 moxia 确认无回收站需求后再做。
- 图标 probe 字节复用、host 级正/负缓存、总超时+context 透传：本次未做（已有候选上限与并发限制）。
- 虚拟列表未引入：content-visibility 已覆盖千级；万级书签建议再评估。
- ARM64 为 QEMU 模拟构建，构建慢；实机未测。CI 失败时会回退仅 AMD64 并报告。
- synchronous=NORMAL + WAL：断电可能丢最近几秒事务（点击计数/笔记自动保存），不损坏库；介意可在报告后要求改回 FULL。
- KeepAlive 缓存设置页状态：外部数据变化后切回可能看到旧扫描结果，手动刷新即可。
- 拼音首次搜索需下载 314KB（gzip 144KB）字典，加载完成前拼音匹配暂不可用（子串匹配正常）。

## 八、回滚
- 镜像回滚：compose 把 `latest` 换成旧提交 SHA 标签（Docker Hub/GHCR 均保留），`docker compose pull && docker compose up -d`。
- 数据库：WAL 转换不可逆但兼容旧版程序读取；回滚旧镜像可直接读同一 database 目录。索引保留无害。
- 低资源模式：去掉环境变量重启即恢复默认。

## 九、后续建议
1. 确认后做软删除物理清理 + 定期 VACUUM。
2. 图标链路 probe 字节复用与 host 缓存、接口总超时。
3. 万级书签时分组虚拟化；笔记列表摘要化、文件列表分页。
4. CI 冒烟测试（启动容器验 3002）与 sha 标签保留策略。
