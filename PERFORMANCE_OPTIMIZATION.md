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
- SQLite：WAL + synchronous=NORMAL（断电可丢最近事务、不损坏库；未用 OFF）+ busy_timeout=5000 + cache_size=-4000（每连接 4MiB，低资源 -1000/1MiB）；连接池上限 4（低资源 2）、MaxIdleConns=1；GORM SkipDefaultTransaction。（第二轮复查后：PrepareStmt 与 txlock=immediate 已回退，见第十节）
- 复合索引（AutoMigrate 自动创建，可重复执行）：item_icon(user_id, item_icon_group_id, sort)、item_icon_group(user_id, sort)、file(user_id)、user(token)、module_config(user_id, name)、system_setting(config_name)。均为普通索引，未加唯一约束，避免存量重复行导致迁移失败。
- 新增聚合接口 `POST /panel/itemIcon/getListAll`（旧 getListByGroupId 保留，扩展兼容）；前端首页改为分组+全部书签 2 请求，带序号防竞态。
- 分组列表去读事务；默认组只归拢无分组图标。
- 公开用户 60 秒缓存；token 缓存 1 分钟→30 分钟。
- 监控缓存 3→5 秒、CPU 采样互斥防击穿、缓存加清理间隔、去掉热路径 Debug 日志。
- 图标搜索缓存改有界 LRU（128 条，低资源 32）+ 失败负缓存 60 秒；Transport/Client 全局单例复用（igoutu/Iconify/链接体检）；链接体检与图标补全改固定 worker pool（低资源减半并发）；favicon 候选探测上限 12、并发 6。
- 取色：本地读入限 2MB、解码前像素上限（4096 边长/16MP）、ICO 尺寸上限 1024。
- 图片清理引用集合查表（线性）；文件列表去掉重复 Count；SaveSort 单条 CASE 批量更新；图标补全更新收进单事务；批量导入 CreateInBatches(200)+单事务、响应只回数量；上传限单文件 20MB、总 32/64MB、临时文件 RemoveAll。
- 静态资源：gzip 中间件（文本类，BestSpeed，sync.Pool；图片/字体/上传不压）、/assets immutable 一年、/uploads 30 天、index no-cache；日志只记 API；HTTP Server ReadHeader/Idle 超时。自写静态 handler 修复 gin Static 预设 404 与 gzip 叠加的状态码问题。
- 日志轮转 5MB/文件、当前+3 备份共 4 份；validator 单例。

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
- SQLite 页缓存每连接 4MiB→1MiB、连接池 4→2（空闲 RSS 开/关实测无差异，约 33MB，省的是峰值与缓存上限）；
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
| 首页首屏 JS | 入口 589KB+首页 1040KB（gzip 约 549KB） | vendor-vue 168KB+vendor-naive 774KB+首页约 117KB（gzip 约 307KB，拼音约 228KB 懒加载不计入首屏） |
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
- 图标 probe 字节复用、host 级正/负缓存：未做。总超时+context 透传已在第二轮复查补上（链接体检 2 分钟、图标补全 5 分钟）。
- 虚拟列表未引入：content-visibility 已覆盖千级；万级书签建议再评估。
- ARM64 为 QEMU 模拟构建，构建慢；实机未测。CI 任一架构构建失败则整次不发布，latest 停留在旧版（无自动降级）。
- synchronous=NORMAL + WAL：断电可能丢最近几秒事务（点击计数/笔记自动保存），不损坏库；介意可在报告后要求改回 FULL。
- KeepAlive 缓存设置页状态：外部数据变化后切回可能看到旧扫描结果，手动刷新即可。
- 拼音首次搜索需下载约 228KB 字典，加载完成前拼音匹配暂不可用（子串匹配正常），加载完成后当前搜索自动刷新（第二轮复查修复）。

## 八、回滚
- 镜像回滚：compose 把 `latest` 换成旧提交 SHA 标签（Docker Hub/GHCR 均保留），`docker compose pull && docker compose up -d`。
- 数据库：WAL 转换不可逆但兼容旧版程序读取；回滚旧镜像可直接读同一 database 目录。索引保留无害。
- 低资源模式：去掉环境变量重启即恢复默认。

## 九、后续建议
1. 确认后做软删除物理清理 + 定期 VACUUM。
2. 图标链路 probe 字节复用与 host 缓存、接口总超时。
3. 万级书签时分组虚拟化；笔记列表摘要化、文件列表分页。
4. CI 冒烟测试（启动容器验 3002）与 sha 标签保留策略。

## 十、第二轮独立复查（2027-01-02）

不默认首轮修改正确，按后端并发/缓存/DB、前端、Docker/配置三路独立审查（git diff + 源码 + 实测），发现并修复以下问题：

### 高
1. **会话吊销失效**：改密/管理员重置/降权/删除后旧会话仍可用（token 缓存 30 分钟 + session 表回落不校验）。修复：改密/编辑/删除时吊销持久化会话并清两级缓存，管理员编辑按 ID 查旧用户，缓存命中校验 Status。实测降权/改名/删除/改密后旧会话均返回 1001。
2. **gzip 破坏状态码**：404/405 变 200 空 gzip、304 变 200 垃圾字节、Range 语义错误、gzip;q=0 仍压缩。修复：缓冲 writer 仅 200 且 ≥1KB 文本类才压缩，跳过 Range/HEAD，正确解析 q 值；长缓存只给 200，uploads 改 private。
3. **图片清理误删**：文件名正则大小写敏感且不含空格/中文，被引用的 `ABC123.PNG`、`my icon.png` 被删。修复：Aho-Corasick 大小写不敏感子串匹配（含 URL 编码变体），宁留勿删，加单元测试。

### 中
4. validator 单例并发 race + 翻译注册无界泄漏 → init 注册一次复用，32 并发 race 测试通过。
5. 日志轮转 writer 无锁 race → 加 mutex + zapcore.Lock，Rename 错误处理。
6. 公开用户缓存删除/禁用后访客仍可访问 60 秒 → 查询加 status=1，用户变更时失效缓存。
7. 404 也发一年 immutable 缓存 → 只对 200 发长缓存。
8. AutoMigrate 失败被吞、带病启动、写操作假报成功 → 迁移失败拒绝启动；recordClick/图标补全查 Commit/RowsAffected 错误。
9. 图标搜索缓存是 FIFO 不是 LRU、空结果缓存 10 分钟放大上游故障 → 真 LRU，空结果不缓存，部分失败只缓存 60 秒。
10. 出站请求无总超时/context、候选数上限未覆盖所有路径 → 链接体检 2 分钟/图标补全 5 分钟总超时并透传 context，全局信号量 32，候选总上限 16。
11. PrepareStmt 语句缓存无界、cache_size 按连接倍增、txlock 让读事务拿写锁 → 回退 PrepareStmt 与 txlock，cache_size 改每连接 4MiB（低资源 1MiB），MaxIdleConns=1。
12. 前端 moduleConfig 缓存无用户维度，token 过期换账号会串配置甚至写回他人监控列表 → key 带 token、只缓存成功、保存后失效、返回深拷贝。
13. 拼音字典加载完成后搜索结果不刷新 → 响应式版本号触发重算，实测加载完自动出现结果。
14. 异步组件挂载即下载（报告“首次打开才下载”不成立）→ v-if 首次打开才挂载，加载失败有重试（整页刷新取新 chunk）。
15. content-visibility 固定估高 320px 与真实高度偏差大、滚动/拖拽跳动 → 按图标数与样式动态估高，拖拽期间禁用。
16. 聚合加载失败清空书签、刷新丢搜索状态 → 失败保留旧数据并报错，刷新后重新过滤。
17. workflow_dispatch 可从任意分支覆盖 latest、cancel-in-progress 可能双仓不一致 → latest 仅 main，改串行排队。
18. 低资源模式三处重复解析不一致、非法值静默失效、无启动日志 → 单一解析（true/1/yes/on），非法值警告，启动打印 ON/OFF。实测并发 16→8 生效；空闲 RSS 开/关无差异（约 33MB）。

### 低
19. AppLoader 失败组件永久缓存、loading 竞态；KeepAlive 残留密码表单/多选状态（UserInfo/UploadFileManager 排除）；Style 防抖关标签丢保存（本地即时写+keepalive flush）；时钟 hideSecond 切换不重排；监控闩锁挂死（15 秒复位）；移动端账户卡片遮挡 Logo/时钟（小屏只显示头像）；常用分组编辑把域名写进描述（独立字段）；SaveSort 重复 id 取最后；UploadFiles 加图片白名单；监控 disk 缓存上限 64；Dockerfile 前端恢复 COPY .（选择性清单有静默漏文件风险）；运行时删 bash/tzdata；offline compose 声明 platform amd64；compose 加低资源模式注释示例。

### 回退的过度优化
PrepareStmt、txlock=immediate、前端选择性 COPY 清单、公开用户/token 缓存的授权滞后（保留缓存但补失效与 Status 校验）。

### 复查验证（实测）
- go vet、go test ./... 通过；base/system/panel/cmn/sucaiIcons/siteFavicon/lowresource/router race 通过。
- 后端冒烟 37/37：会话吊销、gzip 状态码/304/Range/q=0、图片清理不误删、低资源 ON/OFF/非法值日志。
- 前端 type-check + 生产构建通过；Playwright mock 实测 17/17：三 chunk 懒挂载、拼音加载后自动刷新、moduleConfig 不串、移动端 390px、搜索状态保持。
- 旧库兼容：删索引/列并切回 delete journal 的旧库连启两次正常，索引/列自动补齐（首轮复查实测）。
- 扩展兼容：逐个核对 Chrome/Firefox 扩展调用的接口，addMultiple 响应改 {count} 不影响扩展，旧接口保留。
- 未执行：Docker 本地构建（无 Docker，靠 CI）、ARM64 实机、10000 书签、多用户高压、长时间运行、GHCR 摘要匿名复核（审批超时）。

### 剩余风险
- 管理员无“禁用用户”前端开关（后端 Status 校验与吊销已就绪，编辑接口不含 Status 字段以免误禁用）。
- Alpine 3.18 / Go 1.21 已 EOL，根源是 go-sqlite3 版本旧，长期需升级依赖后跟随新 Alpine。
- package-lock.json 已与 package.json 脱节（项目用 pnpm），npm ci 会报错，建议后续删除或标注。
- WAL+NORMAL 断电丢最近事务、软删除不清理、万级书签虚拟列表等同第七节。

## 十一、第三阶段极致轻量化专项（2027-01-02）

### 审计与基线
三路只读审计（前端/依赖、后端/SQLite、Docker/资源），前两阶段成果核实在位，不重复实施。基线环境：Linux x86_64、4 核、Node v24.22.1、Go 1.21.13，本地临时目录、静态二进制+prebuilt/web。基线实测：dist 1,924,987 B / 73 文件；首屏 JS+CSS gz6 约 350 KB（vendor-naive gz6 210,790 B、vendor-vue raw 167,811 B、ImportExport chunk 72,777 B）；二进制 24,860,416 B；启动 0.16s；空闲 RSS 32 MB；低资源模式开/关 RSS 无差异。本地无 Docker，镜像靠 CI；ARM 无实机，标记待验证。

### 分级清单与实施（SP3-1～12，全部完成，无回滚）
- SP3-1 crypto-js 全量改按需 `crypto-js/md5`：ImportExport chunk 72,777→21,996 B（-69.8%），MD5 输出等价验证。
- SP3-2 删死依赖 vuedraggable、@vueuse/core 及无人调用的 useBasicLayout；axios/crypto-js/@iconify/vue 移入 dependencies；pnpm-lock 以 pnpm@8.15.9 同步，--frozen-lockfile 验证通过。
- SP3-3 Iconify 按需加载：manualChunks 排除 @iconify、SvgIconOnline 异步组件、common barrel 改直接路径导入 19 处；vendor-vue 167,811→148,264 B，iconify 独立懒 chunk 19,483 B。在线图标浏览器实渲染未做（无 Playwright/Chromium 受策略限制），以 chunk 分析+冒烟代替，如实标注。
- SP3-4 resize rAF 合并、Style 本地写防抖 200ms（flush 保留）、SearchBox 定时器清理、NotePanel 卸载 flush 草稿。
- SP3-5 删 /test 死路由与死资源（start_sky.jpg 等、public/logo.png 等、config/、4 个未用 svg 图标），删前全仓 grep 零引用；默认壁纸、common-icons 24 个未动。
- SP3-6 单图标类出站接口统一并发信号量（32）+30s context 超时，共享 Transport（MaxIdleConnsPerHost=8），probeLink 限量 drain。副作用：igoutu 不可达时搜索 30s 截止（原可拖 60s+）。
- SP3-7 ItemIcon.User 不再序列化（每条省约 280 B 空对象），decode 后清空 JSON 原文双份驻留；前端与扩展均不依赖该字段，已复核。
- SP3-8 取色并发上限 2；favicon host 级失败负缓存 60s（上限 512 条，成功不缓存）；图标落盘内容 SHA-256 命名+同用户同路径复用 File 行，重复获取不新增文件/行。跨天同图标仍新增一行；并发同内容极端竞态仍可能双插（未加唯一索引，避免存量重复迁移风险）。
- SP3-9 修复 UsersApi.Deletes 误删 ModuleConfig、漏删 UserConfig。
- SP3-10 hashed /assets/ gzip 改 DefaultCompression，API 保持 BestSpeed；首屏四件套 359,395→304,417 B（-15.3%），304/404/Range 语义不回归。
- SP3-11 .dockerignore 补嵌套 *.db/*.zip/*.log/conf/uploads；database/runtime 因会误杀 Go 包路径只用一层嵌套模式并注释。
- SP3-12 compose 三份+README 加日志轮转（10m×3）；Dockerfile 删无用途 apk bash 与冗余 -config 层（启动自生成配置已实测）。

### 性能对照（真实测量）
| 指标 | 基线 | 现在 | 变化 |
|---|---:|---:|---:|
| dist 总量 | 1,924,987 B | 1,803,602 B | -6.3% |
| 首屏 gz6 | ~350 KB | 302,611 B | ≈-13.5% |
| vendor-vue raw | 167,811 B | 148,264 B | -11.6% |
| ImportExport chunk | 72,777 B | 21,996 B | -69.8% |
| 二进制 | 24,860,416 B | 24,879,136 B | +0.1% |
| 启动 / 空闲 RSS | 0.16s / 32 MB | 0.15s / 32.8 MB | 基本不变 |

### 测试
通过：npm run build（type-check+build-only）、go vet、go test ./...（含新增负缓存/去重测试）、siteFavicon/sucaiIcons/panel/router race、本地冒烟（登录、getListAll 无 user、图标去重、死站负缓存 6.01s→0.00s、取色、Iconify 搜索、/test 404、gzip/304/404）、CI 多架构构建、Docker Hub latest 更新与摘要核对（digest sha256:f2cf7ba4…，2027-01-02T10:10:30Z）。未执行：Docker 本地构建、ARM 实机、在线图标浏览器实渲染、导入导出浏览器 UI 实操、10000 书签、多用户高压、长稳、GHCR 摘要与 registry 标签级核对（审批超时未重试）。

### 需确认事项（只出方案，未执行）
1. vendor-naive 分包取舍：去掉 manualChunk 首屏 gz6 约 -56 KB，但 entry 混合发版全量失效；深导入方案改动面大且升级脆弱。
2. captcha 死代码删除（前后端均未接通，base64Captcha 字体资源可能占二进制数 MB，需构建对比验证）与登录验证码功能去留。
3. Alpine 3.18/Go 1.21/Node 20 EOL 升级链（先 go-sqlite3，再 Go，再 Alpine 同步，Node/pnpm 单独一轮）。
4. package-lock.json 删除（与 pnpm 漂移，npm 构建出不同应用）。
5. 软删除物理清理（回收站需求）、RecordClick 聚合落库（崩溃丢计数）、导入 body 上限、PWA 去留、axios 换 fetch、拼音加载时机、/custom 注入方式、compose healthcheck/runtime 卷/镜像改名、运行时 USER（需权限迁移）、arm64 交叉编译替代 QEMU、workflow paths-ignore 与缓存策略、doc/ 上游 donate/qq 残留清理、MySQL/Redis 双驱动去留、管理员禁用开关。

### 回滚
每项 SP3-x 独立可回滚：前端项恢复对应文件与 package.json/pnpm-lock 并重建 dist；后端项恢复对应 Go 文件重建静态二进制；Docker/compose 项恢复配置文件。数据无结构变更，旧数据库直接兼容；图标内容寻址新文件与旧文件共存，图片清理可回收未引用旧文件。
