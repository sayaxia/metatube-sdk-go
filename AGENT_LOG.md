# AGENT_LOG — MetaTube (LTX fork) 服务端

**追加式日志。任何智能体改完代码，都要在文件末尾追加一条，不删改旧条目。**

- 一条记录 = 一次完整改动（一个主题），写完再开始下一个主题。
- 字段固定：改动 / 文件 / 验证 / 部署·发版 / 待办·风险。
- 日志里**不写**真实番号、内网 IP、密钥值、含用户名的绝对路径。

格式模板：

```markdown
## YYYY-MM-DD HH:MM · <智能体名> · <一句话标题>
- 改动：
- 文件：
- 验证：
- 部署/发版：
- 待办/风险：
```

---

## 2026-11-15 ~ 11-16 · WorkBuddy · 内置控制台 + 桌面面板 + 应用图标

- 改动：
  - 新增内置 Web 控制台 `/ui`（单文件前端）：总览只显示"最近搜索"（同番号聚合一行）、点详情出可读弹窗、请求日志独立页、搜索后可选自动翻译标题/演员/发售日期。
  - 新增请求日志中间件与 `/v1/logs`（内存环形缓冲 500 条，单响应体捕获上限 4MB，查询串里的 token/appid/key 自动打码）。
  - 新增 Windows 桌面面板 `metatube-panel.exe`（纯 Go WebView2 + Win32 子类化 + 托盘 + 高 DPI + 面板反代），负责拉起/停止/重启服务、一键退出。
  - 新增翻译引擎凭据管理 `/v1/translate/config`：`translate.json` 存密钥、mtime 热重载、PUT 合并写回、GET 只回打码值。
  - 新增 `MT_TRANSLATE_JSON` 环境变量基线（容器不挂 volume 时的方案），优先级 `query > 文件 > 环境变量 > 空`。
  - 新增应用图标：官方 logo → 9 尺寸 ICO → `windres` 生成 `.syso` 编进两个 exe；面板窗口/托盘改用同一枚图标，删掉手绘占位图。
  - **明确删除**：实时 API 用量百分比、额度电池、校准、peers 汇总整套代码（用户判断"只看本机没有意义，大头在 Docker 端"）。
- 文件：
  `route/logs.go`、`route/translate.go`、`route/translateconfig.go`(+`_test.go`)、`route/panel.go`、`route/route.go`、
  `route/ui/index.html`、`cmd/panel/{main,win,main_other}.go`、`cmd/panel/icon_windows_test.go`、
  `internal/iconres/{icon.go,icon_test.go,gen-icon.py,metatube.ico,metatube.png}`、
  `cmd/{panel,server}/icon_windows_amd64.syso`、`FORK.md`、`README*.md`、`.github/workflows/release.yml`
- 验证：gofmt / `go vet` / route+iconres+panel 单测 / Windows 编译 / Linux 交叉编译 / 内联 JS `node --check` 全过；解析 exe PE 资源确认 9 尺寸图标齐全、四角 alpha=0。
- 部署/发版：`v1.4.0-ltx.9` 已推送，Release 8 个资产（2 exe + 双架构镜像包 + 校验 + compose + INSTALL），GHCR `:ltx` 与 `:1.4.0-ltx.N` 同 digest。
- 待办/风险：
  - NAS Docker 端**需手动** `docker-compose pull && docker-compose up -d` 才切到新镜像。
  - 旧面板进程要退出重启才能看到新界面/图标。
  - Windows exe 在 CI 里由 `ubuntu-latest` 交叉编译（`windows-latest` 会无日志卡死），不要改回。

---

## 2026-11-12 · WorkBuddy · 全库重刷事故与翻译回退

- 改动：定位"2889 条标题/简介变日文"的根因——DeepL 免费额度耗尽后翻译返回原文，插件把原文写回 Plex。服务端配合修复百度系引擎 `error_code` 数字解码失败问题；前端补错误提示与"测试连接"。
- 文件：`translate/baidu/baidu.go`、`translate/baiduai/baiduai.go`、`route/ui/index.html`。
- 验证：批量翻译接口实测返回中文；`go build` / `go vet` 通过。
- 部署/发版：随 `v1.4.0-ltx.8` 发布。
- 待办/风险：翻译额度是硬约束，批量刷新前必须先确认额度；Butler 的"每三天更新元数据 + 维护期间刷新全部内容"已建议关闭。

---

## 2026-11-16 22:40 · WorkBuddy · 建立多智能体交接文档

- 改动：新增本文件与 [`AGENTS.md`](AGENTS.md)，明确铁律、目录地图、验证清单、发版流程、文档更新义务与多智能体协作规则。
- 文件：`AGENTS.md`、`AGENT_LOG.md`。
- 验证：内容与当前代码/CI 实际状态逐项核对（tag、workflow、脚本路径、测试命令）。
- 部署/发版：无，仅文档。
- 待办/风险：后续智能体必须保持本文件与代码同步，否则以本文件为准追责到"最近一条日志"。

---

## 2026-11-16 22:33 · WorkBuddy · 项目目录迁移到 C:/Script/metatube

- 改动：仓库从 WorkBuddy 会话工作区 `metatube/` 迁到 `C:/Script/metatube/metatube-server-ltx`；
  姊妹插件仓库迁到同级 `metatube-plex-plugins`；构建脚本、exe 运行时、离线回归测试统一放到 `_tools/`。
  `build-win.sh` 改为指向新仓库路径，并改用系统 PATH 的 `go`（与旧便携版同为 go1.27.3，不再依赖 `tools/go`）。
- 文件：`AGENTS.md`（工作目录、目录布局、构建命令）、本日志；仓库外 `_tools/build-win.sh`、`_tools/_subrule/*.py`。
- 验证：`git log` / `git status` 完整、remote 未变；`bash _tools/build-win.sh` 产出两个 exe，
  `metatube-server.exe -version` = `v1.4.0-ltx.9-71ca427`；插件三个回归测试在新路径下全过（75/30/3）。
- 部署/发版：无，仅目录与文档调整。
- 待办/风险：旧工作区遗留 `tools/go`（268 MB 便携 Go）未删，择机清理；
  若还有脚本写死旧路径，需同步修正。

## 2026-11-16 23:05 · WorkBuddy · 版本号体系独立（4.x）+ CI 三平台产物 + 本轮说明

- 改动：
  - 版本号与上游彻底解耦：仓库根新增 `VERSION`（当前 `4.0.0`）作为唯一来源。本地改动 PATCH +1
    （4.0.1、4.0.2 …），推送发版 MINOR +1、PATCH 归零 → `4.1.0`，tag 为**两点式** `v4.1`；
    发布后本地再改即 4.1.1、4.1.2 …，下次发版 4.2。旧编号 `v1.4.0-ltx.N` 停用。
  - 新增 `scripts/version.sh`：`show` / `bump` / `release` / `verify`。`release` 会校验
    `notes/<版本>.md` 存在，缺失时生成模板并中止；默认只做本地提交，`--tag` 才打 tag，
    `--push` 才推送（铁律：不擅自推送）。
  - 新增 `notes/` 目录：每个发布版本一个文件，只写本轮改动；`release.yml` 在 Prepare 阶段
    调 `version.sh verify` 校验 tag / VERSION / notes 三者自洽，不自洽直接失败。
  - `release.yml` 增加 `linux` 矩阵 job（amd64/arm64），编译静态二进制并打成
    `metatube-server-<版本>-linux-<arch>-bin.tar.gz`（含 LICENSE、VERSION、`.sha256`）；
    Release 说明改为「标题 + 本轮改动（notes）+ 资产表 + GHCR」，不再硬编码历史功能清单。
  - `docker.yml`：发布版标签改为 `:<版本>` + `:latest`，**去掉 `:ltx`**；`:dev` 版本串改为
    `dev-<VERSION 文件>-<短 sha>`。仓库 `docker-compose.yaml` 的镜像同步改成 `:latest`。
  - `Makefile` / `_tools/build-win.sh` 的版本号改为读 `VERSION` 文件（git describe 只作兜底）。
  - 新增 `.gitattributes`：`*.sh` 与 `VERSION` 强制 LF，`.syso`/`.ico`/`.png` 标记二进制。
  - 文档：`README.md` / `README.zh-CN.md` 头部说明、版本号章节、镜像标签表、离线安装、
    构建与发版流程全部改写；`FORK.md` 新增「版本号与发版」章节并同步镜像标签；
    `AGENTS.md` §2/§3/§4/§6/§9 同步。
- 文件：`VERSION`、`.gitattributes`、`scripts/version.sh`、`notes/README.md`、`notes/4.1.md`、
  `.github/workflows/{release,docker}.yml`、`Makefile`、`docker-compose.yaml`、
  `README.md`、`README.zh-CN.md`、`FORK.md`、`AGENTS.md`、本日志；仓库外 `_tools/build-win.sh`。
- 验证：`bash -n scripts/version.sh` 通过；`version.sh show` 输出 `4.0.0 → 4.0.1 / 发布 4.1`；
  `version.sh verify v4.1` 正确拒绝（VERSION 不匹配），`verify v4.0` 亦拒绝（缺 notes/4.0.md）；
  `mingw32-make -n server` 确认 ldflags 注入 `Version=4.0.0`；两个 workflow 用 PyYAML 解析通过
  （jobs: prepare/image/linux/windows/release）；`go build ./...`、`GOOS=linux go build ./...` 通过。
- 部署/发版：**未推送、未打 tag**（用户要求先不推）。首次按新体系发版应为 `v4.1`
  （`notes/4.1.md` 已写好）。NAS 上的 compose 引用 `:ltx`，发版后需改成 `:latest` 或固定版本。
- 待办/风险：
  - 发 4.1 后 `:ltx` 停在旧镜像，任何仍引用它的部署不会自动更新。
  - 本次改动与之前两个 docs 提交（`71ca427`、`bf2c2e9`）都还在本地。
  - 插件仓库版本号按用户要求**暂不动**。

## 2026-11-16 23:05 · WorkBuddy · 镜像 tag 改为带 v（`v4.1`）

- 改动：Docker 镜像 tag 从 `<版本>`（`4.1`）改为 **`v<版本>`（`v4.1`）**，与 git tag 一字不差；
  `:latest` 不变。
  - `docker.yml`：Get Version 增加 `tagv` 输出（tag 触发时=`${GITHUB_REF_NAME}` 即 `v4.1`，
    main 触发时=`dev`），发布构建的 tags 用 `tagv`。
  - `release.yml`：本地 `docker load` 镜像名、`docker save`、compose/INSTALL/RELEASE_NOTES
    里的 GHCR 地址统一用 `TAG`（`v4.1`）；资产文件名仍用不加 v 的 `4.1`。
  - 顺带修掉一处旧 bug：main 分支 `build-args` 里写的是 `VERSION=dev-${{ version }}`，而
    `version` 本身已是 `dev-4.0.1-<sha>`，会变成 `dev-dev-4.0.1-<sha>`；现改为直接引用。
  - `Dockerfile`：注释与 `image.title` label 改为 `metatube-server-ltx`。
  - 文档同步：`README.md` / `README.zh-CN.md` / `FORK.md` / `AGENTS.md` / `notes/4.1.md` /
    `scripts/version.sh` 注释，全部改成「镜像 tag 带 v，二进制内部版本号不带」。
- 验证：提取 `release.yml` 的生成脚本本地实跑（`VERSION=4.1 TAG=v4.1`）→ compose
  `image: ghcr.io/sayaxia/metatube-server:v4.1`、INSTALL 里离线导入后镜像名
  `metatube-server:v4.1`、RELEASE_NOTES 显示「镜像标签 `v4.1` 与 `latest`」；
  两个 workflow PyYAML 解析通过。
- 部署/发版：仍未推送、未打 tag。

## 2026-11-16 23:10 · WorkBuddy · 镜像改名 metatube-server-ltx + 临时目录约定

- 改动：
  - **镜像仓库改名**：`ghcr.io/sayaxia/metatube-server` → **`ghcr.io/sayaxia/metatube-server-ltx`**，
    与上游同名镜像彻底区分（避免 `docker pull` 误拉上游版本）。
    - `docker.yml`：`env.IMAGE` 改新名；发布标签仍是 `:v<版本>` + `:latest`，`:dev` 不变。
    - `release.yml`：`docker build/load/save` 的本地镜像名、GHCR 地址、compose/INSTALL/RELEASE_NOTES
      全部换成新名（离线包导入后是 `metatube-server-ltx:v4.1`）。
    - `docker-compose.yaml` 默认镜像改新名。
    - `Dockerfile`：`image.source` label 指向 fork 仓库。
  - **临时目录约定**（用户要求）：新增 `C:/Script/metatube/temp/`（仓库外），排障/试运行产生的脚本、
    日志 dump、截图一律放这里；确认要保留的再挪回项目合适位置；**每次 push 前清一遍**。
    已写入 AGENTS.md 铁律第 9 条、提交前验证清单新增一行、目录布局图，以及 `temp/README.md`；
    `交接提示词.md` 同步（布局、硬约束第 9 条、附二目录表、当前基线刷新到 4.x + 新镜像名）。
- 文件：`.github/workflows/{docker,release}.yml`、`docker-compose.yaml`、`Dockerfile`、`README.md`、
  `README.zh-CN.md`、`FORK.md`、`AGENTS.md`、`notes/4.1.md`、本日志；仓库外 `temp/README.md`、`交接提示词.md`。
- 验证：提取 `release.yml` 生成脚本本地实跑（`VERSION=4.1 TAG=v4.1 OWNER=sayaxia`）→ compose
  `image: ghcr.io/sayaxia/metatube-server-ltx:v4.1`，INSTALL 离线导入名与 `docker pull` 行全部为新名，
  RELEASE_NOTES 含「镜像改名」条目；两个 workflow PyYAML 解析通过；全仓 grep 无旧名残留
  （仅剩 README 里指向上游官方镜像的那一行，属正常引用）。
- 部署/发版：未推送、未打 tag。**NAS 上的 compose 仍写 `metatube-server:ltx`，发 4.1 之后必须改成
  `metatube-server-ltx:latest` 或 `metatube-server-ltx:v4.1`，否则拉不到（新仓库名此前不存在）。**

## 2026-11-16 23:15 · WorkBuddy · 本地 README 与 GitHub README 分离

- 改动（用户要求）：
  - 新增**仓库外** `C:/Script/metatube/本地README.md`：按轮次记录「改了什么 / 动了哪些文件 /
    哪些进了 GitHub README、哪些没进及原因 / 验证 / 撤回或遗留」，并回填了近期各轮
    （4.x 版本体系、镜像 v 标签、镜像改名、目录迁移、控制台+面板+图标、MT_TRANSLATE_JSON、
    11-12 重刷事故）以及「试过又否掉」的方案（exe 事后注入图标、windows-latest、`:ltx` 标签、
    PMS 1.40 插件侧换封面）。
  - 规矩：**本地加过又删掉的内容不进 GitHub README**；GitHub README/FORK 只写成品当前真实能力；
    本地 README 绝不上传（也不 `git add -f`）。
  - `AGENTS.md`：铁律新增第 10 条；§6 发版前必做 b 项补「只写最终保留的能力」；§9 文档义务表加一行。
  - `.gitignore`：加 `本地README.md` / `LOCAL_README.md` / `*.local.md` 防呆（已用 check-ignore 验证）。
  - 顺带修 README.zh-CN 里一个**不可用的示例**：`replace ... => github.com/sayaxia/metatube-sdk-go v4.1`
    违反 Go 主版本路径规则（v2+ 需 `/v4` 后缀），`go` 会直接拒绝；改为本地源码路径替换并注明原因。
- 文件：`AGENTS.md`、`.gitignore`、`README.zh-CN.md`、本日志；仓库外 `本地README.md`、`交接提示词.md`。
- 验证：`git check-ignore -v 本地README.md` 命中；文档改动无代码影响；`go build ./...` 未受影响（未动代码）。
- 部署/发版：未推送、未打 tag。用户会自行重新拉镜像、重建 NAS 容器，不代为操作。

## 2026-11-16 23:15 · WorkBuddy · 首次按 4.x 体系发布 v4.1（已推送）

- 改动：把 6 个本地提交推上 GitHub，并按新版本体系发布第一个版本。
  - `scripts/version.sh release --tag`：`VERSION` 4.0.0 → **4.1.0**，本地打 tag **`v4.1`**
    （commit `c199514`），随后推 `main`（`3a3ef01..c199514`）与 tag。
  - 插件仓库同步推送 `main`（`86b2c28..f1acd5f`），其中 `b70e3a7` 改了 bundle，
    自动产出插件 Release **`v2026.1116.1517.0-f1acd5f`**。
- 发版核验（全部实测）：
  - CI 全绿：Test / Linter / CodeQL / Image amd64 / Image arm64 / Linux binary amd64+arm64 /
    Windows binaries / Prepare / Publish Release / Publish Docker Image(tag) 均 success。
  - Release `v4.1`（`metatube-server-ltx v4.1`）共 **12 个资产**：4 个 Linux tar.gz（amd64/arm64 ×
    裸二进制/镜像包）+ 4 个 `.sha256` + `metatube-server.exe`(46.87 MB) + `metatube-panel.exe`(7.96 MB)
    + `docker-compose.yml` + `INSTALL.md`；说明正文只含本轮 `notes/4.1.md` 内容。
  - 下载 `metatube-server-4.1-linux-amd64.tar.gz` 实算 SHA-256 与 Release 提供的 `.sha256` **一致**
    （`02662930…`）；解包读 `manifest.json` → 镜像名 **`metatube-server-ltx:v4.1`**，
    label `image.title=metatube-server-ltx` / `image.version=4.1`。
  - 下载 `metatube-server.exe` 实跑 `env -u VERSION ./metatube-server.exe -version` →
    **`v4.1-c199514`**（版本与提交号都对）。
  - GHCR：`:v4.1` 与 `:latest` 同一 digest **`sha256:593bd2a8…`**，manifest list 含 linux/amd64 +
    linux/arm64（Docker v2 manifest list，DSM 18.09 可拉）；`:dev` 单独 digest（main 构建）。
  - 包是私有的：匿名 token 拉 manifest 返回 DENIED，需带 GitHub token 换 GHCR token 才能查。
- 部署/发版：服务端与插件**均已推送**，服务端 Release `v4.1` 是当前线上版本；
  旧编号 `v1.4.0-ltx.N` 与 `:ltx` 标签正式停用（历史镜像未删除）。
- 待办/风险：
  - NAS 上 compose 仍写 `metatube-server:ltx`，**必须改成 `metatube-server-ltx:v4.1`（或 `:latest`）**
    并重建容器；旧容器名 `metatube` 要先 `docker rm -f`。
  - 插件工作区那 6 个「三层翻译保底」文件仍未提交、未部署，本轮刻意没碰。
  - 下次本地改动从 `4.1.1` 起（`version.sh bump`），下次发布为 `v4.2`。

## 2026-11-16 23:54 · Doubao · 核对线上容器：已运行 v4.1（无代码改动）

- 改动：无代码改动。核对 NAS 容器实际运行版本，关闭此前「容器还没换到 v4.1」的遗留项。
- 文件：本日志；仓库外 `交接提示词.md`、`本地README.md` 的状态描述同步修正。
- 验证：`GET http://<NAS-A>:8080/v1/status` 返回
  `version=v4.1-c199514ef0f6c5bd90831c7f0e29719e718cd320`（= tag `v4.1`）、`goos=linux`、`goarch=amd64`；
  容器 uptime 连续增长，推算约 23:46 启动。GHCR `:v4.1` 与 `:latest` 同一 digest `sha256:593bd2a8…`，
  `:dev` 单独 digest。
- 部署/发版：无，仅核对。
- 待办/风险：本机无法确认容器所用 image digest（SSH 到 <NAS-A> 用默认密钥被拒、本机无 docker CLI），
  版本串带完整 commit 可认定跑的是 v4.1 镜像。若 NAS 上的 compose 还留着旧镜像名 `metatube-server:ltx`，
  下次 `up -d` 会拉不到新版，建议一并改成 `metatube-server-ltx:v4.1`（或 `:latest`）。
## 2026-11-22 17:10 · WorkBuddy · 面板端口被系统保留区间占用 → 加自动顺延

- 现象：迁目录后面板启动失败，弹「面板端口 8918 无法监听：listen tcp 127.0.0.1:8918: bind:
  An attempt was made to access a socket in a way forbidden by its access permissions」
  （WinError 10013 / WSAEACCES）。**不是路径问题，也不是端口冲突**。
- 根因：Hyper-V / WinNAT 把 `8902-9001` 整段列入 TCP 保留区间，8918 落在其中；
  本机动态端口范围被改窄成 `1024-14999`（默认应为 49152-65535），所以 8xxx/9xxx 反复中招。
  保留区间每次重启会重排，表现为「昨天能开今天打不开」。
  排查命令：`netsh interface ipv4 show excludedportrange protocol=tcp`、`netsh int ipv4 show dynamicport tcp`。
- 改动：
  - `cmd/panel/config.go`：新增常量 `defaultPanelPort = 8081`，`defaultConfig()` 与 `normalize()`
    的兜底值从硬编码 `8918` 改为引用它（用户当前 `panel.json` 就是 8081）。
  - `cmd/panel/server.go`：`start()` 改为**绑不上就顺延**——从配置端口往后试最多 300 个
    （跳过 `service_port`，绝不抢服务端口），成功则记录日志、把实际端口写回 `panel.json`
    并继续启动；300 个都失败才报错退出。顺延只发生在启动阶段，运行期不会漂移。
  - `AGENTS.md` §8 新增「Windows 面板端口」小节（症状、排查命令、本机动态范围、自愈行为）。
- 验证：
  - `netsh` 输出确认 `8902-9001` 等区间；Python bind 实测 8918/8919/8920 全部 WSAEACCES，18918 正常。
  - 首次实现 `probeLimit=20` 实测**不够**（8918+20=8937 仍在 8902-9001 内），改为 300 后复测：
    日志 `面板端口 8918 不可用（…9001…），改用 9002`，配置写回 `panel_port: 9002`，
    `curl /panel/info` 返回 200。测试用独立 `-config` 文件，未污染线上 `panel.json`。
  - `go vet ./cmd/panel/` 通过；新 exe 编译到 `temp/`（运行中的面板锁着目标文件，不能就地覆盖）。
- 部署：用户已用 `panel_port: 8081` 让面板恢复正常；**新 exe 尚未替换**，待关面板后覆盖
  `_tools/metatube-win/metatube-panel.exe`。
- 备注：`cmd` 目录保持原名（用户决定），因为 `cmd/server` 同时用于 Windows 与 Linux/Docker。
## 2026-11-22 17:50 · WorkBuddy · 仓库外目录 `_tools` 改名 `metatube-win` 并扁平化

- 触发：用户把 `C:/Script/metatube/_tools` 改名为 `metatube-win`；改名后内层仍有同名
  `metatube-win/`，形成 `metatube-win/metatube-win/*.exe` 双层重名。经确认改为**扁平化**：
  内层的 exe / panel.json / translate.json / data / start.bat 全部上提到 `metatube-win/` 根，
  删掉内层目录。
- 新布局：`C:/Script/metatube/metatube-win/` 同层放 `build-win.sh`、`compare_bundle.py`、
  `_subrule/`、`metatube-panel.exe`、`metatube-server.exe`、`panel.json`、`translate.json`、
  `start.bat`、`data/`、`metatube-service.log`。
- 连带修正：
  - `panel.json` 的 `service_exe` 先改成绝对路径（当时以为必须绝对），后续修正见下一条 18:11 记录。
  - `build-win.sh`：`out="$here/metatube-win"` 改为 `out="$here"`，用法注释同步。
  - 本仓库 `AGENTS.md`（目录布局、构建命令、`service_exe` 说明）与 `cmd/panel/config.go` 注释；
    `AGENT_LOG.md` 历史条目保持原样。
  - 姊妹仓库 `metatube-plex-plugins/AGENTS.md`、仓库外 `交接提示词.md`、`本地README.md`、
    `temp/README.md` 同步。
- 验证：`metatube-panel.exe -no-window -no-service` 启动后 `/panel/info` 返回 200，进程正常退出；
  `start.bat` 靠 `%~dp0` 相对定位无需改；桌面/开始菜单无旧路径快捷方式，计划任务无相关项。
- 备注：顺带发现本地 `metatube-server.exe` 仍是 `v1.4.0-ltx.9-bf2c2e9`（11-16 编译），
  落后于已发布的 `v4.1`；不影响面板，需要时跑 `bash metatube-win/build-win.sh` 重编。
## 2026-11-22 18:11 · WorkBuddy · `service_exe` 相对路径多拼一层 → 面板拉不起后端，加自愈

- 用户反馈：按上一轮提示把 `service_exe` 写成 `metatube-win\metatube-server.exe` 后面板起不来后端。
  面板日志 `%LOCALAPPDATA%\MetaTubePanel\panel.log` 直接给出原因：
  `自动启动服务：找不到服务端程序：C://Script//metatube//metatube-win//metatube-win//metatube-server.exe`。
  因为 `normalize()` 对**任何相对路径**都按面板 exe 目录 `filepath.Join` 一次；扁平化后面板本身就在
  `metatube-win/` 里，再写一层 `metatube-win\` 正好拼成双层。
- 顺手踩到的第二个坑：手改成绝对路径但 JSON 里只写单个反斜杠，面板报
  `解析 panel.json 失败：invalid escape sequence \m in string`（`\m`）。**JSON 里路径的 `\` 必须成对**。
- 改动：
  - `panel.json`：`service_exe` 改为**空字符串**（等价于「面板同目录的 `metatube-server.exe`」）。
  - `cmd/panel/config.go`：新增 `serviceExePath()` 统一解析——空 → `exeDir()/metatube-server.exe`、
    相对 → 相对 `exeDir()` 拼接、绝对 → 原样；`normalize()` **不再改写** `ServiceExe`，所以 `panel.json`
    里的空值不会因为面板回写配置而变成绝对路径，整个目录搬走依旧可用。`/panel/info` 与 `/panel/status`
    返回解析后的真实路径。
  - `cmd/panel/service.go`：`service` 增加 `cfgPath`（`newService(cfg, cfgPath)`）；`Start()` 在
    `os.Stat(exe)` 失败时回退到 `exeDir()/filepath.Base(exe)`，命中则用它、记一行日志，并把纠正后的
    绝对路径 `SaveConfig` 写回 `panel.json`；两者都不存在才报原来的错。
  - `AGENTS.md` §8 改写（留空最稳 + 两种手写踩坑 + 自愈行为）；`FORK.md` 配置示例同步。
- 验证：
  - 故意把 `service_exe` 写成 `metatube-win\metatube-server.exe`：日志出现
    `service_exe 指向的 ...\metatube-win\metatube-server.exe 不存在，改用同目录的 ...\metatube-server.exe`，
    `8080` / `8081` 均 200，`panel.json` 被写回绝对路径（自愈生效）。
  - 再改回空字符串：`8080` / `8081` 均 200，配置未被无谓重写。
  - `go vet ./cmd/panel/` 通过、`gofmt -l` 无输出；新 exe 已替换 `metatube-win/metatube-panel.exe`
    （旧版备份 `temp/metatube-panel.exe.bak2`）。
## 2026-11-22 18:20 · WorkBuddy · 删除 `start.bat`（双击入口统一为面板）

- 理由：面板存在时 `start.bat` 只剩 `start "" metatube-panel.exe --service-port 8080` 再退出，
  等价于双击面板；它还会把 `service_port` **强制成 8080**，覆盖 `panel.json` 里的自定义端口，
  也会架空面板刚加的端口顺延自愈。用户确认不再需要 `MT_NO_PANEL=1` 的控制台模式。
- 处理：文件移到仓库外 `temp/start.bat.bak`（可回退）。
- 文档：`AGENTS.md` §7 改为「日常双击 `metatube-panel.exe`」，并给出控制台排障命令
  `./metatube-server.exe --port 8080 --dsn data/metatube.db --request-timeout 60s`（必须带 dsn，
  否则数据库不落在 `data/`）；`FORK.md` 桌面面板章节同步为双击 exe。
- 代码：`cmd/panel` 里四处提到 `start.bat` 的注释改写（`config.go` 的 serviceArgs、`main.go` 的
  `--service-port`、`service.go` 的 stateExternal 与 data 目录创建），纯注释，无行为变化。
- 验证：`go vet ./cmd/panel/` 与 `gofmt -l cmd/panel/` 均无输出；exe 未重编（注释不影响二进制行为）。
## 2026-12-06 20:15 · WorkBuddy · 摘入上游 12 个提交（一二档功能 + FANZA 依赖链）

- 背景：fork 落后上游 `metatube-community/metatube-sdk-go` 68 个提交，其中 58 个为 CI/chore 无功能。
  用户选定摘「一二档」功能提交；因 FANZA 新方案依赖中间重构，实际按上游时间顺序摘入 **12 个**
  （全部 `cherry-pick -x`，零冲突）：`a39260b` nextjs(#401)、`0a5a664` HEYZO 改版(#398)、
  `7072cad` nextjs→rsc(#404)、`03c2dbc` js.RunVM(#405)、`565cfe3` RunVM ctx(#406)、
  `90743d6` FANZA PreviewSrc(#409)、`2713527` FANZA 搜索换 rsc(#408)、`afc2c26` rsc.FindObject(#410)、
  `0b21188` KIN8 改版(#412)、`98fd624` FANZA 地区错误(#415)、`2ee6ae1` KIN8 reviews(#414)、
  `60bc8db` AV-LEAGUE(#416)。未摘：openapi.yaml(#420) 与其余 CI/chore。
- 教训：FANZA 功能提交不是独立的——#409/#415 建立在 #401→#404→#408→#410 的重构链上，
  单摘功能提交会在 `provider/fanza/fanza.go` 冲突（首次尝试即如此，`searchparse` vs `rsc` 两代方案）。
  另外上游 #388（用户本人 PR，AI 去码后缀剥离）已在 merge-base 之后进入上游，与本地
  `number_trim` 的版本标记方案并存，`common/number` 一带是将来整体 merge 的冲突重灾区。
- 验证（本机，无推送）：
  - `go vet ./...` 仅 dockertest 老依赖在 Windows 的已知报错（与本次无关）；Windows 服务端编译通过。
  - 联网实测：`heyzo` / `kin8tengoku` / `av-league` / `fanza/internal/graphql` 全 PASS（改版站点修复直接得到验证）；
    `common/rsc`、`common/js`、`common/convertor` PASS。
  - FANZA 实测失败（搜索空 / mono actors 空），用 `git worktree` 在摘取前的 `a7f199a` 跑基线同样失败
    （且旧代码还多一个 `bufio.Scanner: token too long`）——失败原因是本机 Clash 7897 未恢复、
    FANZA 直连被地区拦截（dmm 301），**非回归**。等代理恢复后可复验。
- 状态：12 个提交在本地 main（`a7f199a..60bc8db`），工作区干净，**未推送**。推送后 CI 才是完整回归。

## 2026-12-06 20:40 · WorkBuddy · 推送 13 个提交；GitHub push webhook 丢失 → 空提交重触发

- 推送：`a7f199a..7a76f4b`（12 个 cherry-pick + AGENT_LOG）一次成功（直连，代理 7897 仍挂着）。
- 异常：push 送达（`ls-remote` 确认远端 HEAD 已是 `7a76f4b`），但 **20 分钟内零个 workflow run、
  commit check-runs 为 0**——GitHub 把这次 push 事件的 webhook 丢了。排查：仓库 Actions 权限
  enabled/all 正常、githubstatus Actions operational、无未解决事件；`workflow_dispatch` 手动触发
  docker.yml 立即出 run（证明 Actions 本身可用，只有 docker.yml 配了 dispatch）。
- 解决：推空提交 `dd98055`（`ci: retrigger workflows (push event was dropped by GitHub)`），
  四个 workflow（CodeQL / Linter / Test / Publish Docker Image）全部触发并 **全绿**。
- 镜像：`:v4.1` 与 `:latest` digest 未变（`sha256:593bd2a8…`）；`:dev` 更新为
  `sha256:e3976542…`（含本次 12 个上游提交）。未发版，NAS 上运行的 `v4.1` 不受影响；
  要让新 provider 修复生效需另行发版或临时切 `:dev`。
- 备注：今后 push 后若 run 迟迟不出现，先查 `commits/<sha>/check-runs`（total 0 = webhook 丢失），
  空提交重推是可靠解法。

## 2026-12-06 21:30 · WorkBuddy · 发布补丁版 v4.1.1（纯上游 cherry-pick，版本体系支持三点式）

- 用户决定：本版仅摘上游修复、无自有功能改动，发补丁版 4.1.1 而非 4.2。
- 版本体系扩展：`scripts/version.sh verify` 支持三点式补丁 tag（`v4.1.1`：VERSION 必须一字不差；
  两点式 `v4.1`：VERSION 须为 `4.1.x`），`cmd_release` 仍走 MINOR+1 不变；头注释补「补丁发布」规则。
- `VERSION` → `4.1.1`；新建 `notes/4.1.1.md`（HEYZO 改版 / FANZA 预览图与地区报错 / KIN8 改版+评论 /
  AV-LEAGUE / common/rsc 依赖链，均注明上游 PR 号）；`AGENTS.md` 当前版本行与版本规则同步。
- 自检：`verify v4.1.1` / `verify v4.1` / `show` / `release --dry-run` 全部符合预期。
- 流程：commit（chore(release): v4.1.1）→ tag `v4.1.1` → push mine main + tag；CI 触发
  `docker.yml`（推 `:v4.1.1` + `:latest`）与 `release.yml`（二进制/镜像离线包 + Release 说明）。

## 2026-12-06 21:52 · WorkBuddy · v4.1.1 发布完成与核验

- CI（tag `v4.1.1`，commit `35b04de`）：`Publish Docker Image` 与 `Release` 两条 workflow 全绿；
  main push 的 CodeQL/Linter/Test 也绿。本次 tag push 的 webhook 正常，未复现丢失。
- GHCR manifest 直查：`:v4.1.1` 与 `:latest` 同 digest `sha256:45f75edb…`（新），`:v4.1` 未动
  （`593bd2a8…`），`:dev` 更新为 `602a19d2…`（main 的开发镜像）。
- 用户曾反馈「镜像 tag 只打了 dev」：实际是查看时点早于 tag 镜像推送完成/包页面按最新版本排序的显示，
  manifest 直查证实 `:v4.1.1` 存在。注：包 versions 列表 API 需 `read:packages` scope，
  现有 token（gist,repo,workflow）403，核验一律用 manifest HEAD。
- Release `v4.1.1` 已发布：12 资产（linux amd64/arm64 bin 包 + 镜像离线包 + sha256、
  metatube-server.exe、metatube-panel.exe、docker-compose.yml、INSTALL.md）。
- NAS 侧下一步：compose `image` 改 `ghcr.io/sayaxia/metatube-server-ltx:v4.1.1` 后
  `docker-compose pull && up -d` 重建容器，即用上 HEYZO/FANZA/KIN8/AV-LEAGUE 修复。

## 2026-12-13 09:32 · WorkBuddy · v4.1.2 补丁发版与核验

- 触发：googlefree 翻译引擎上游回落到 `http.DefaultClient`（无超时），Google 不可达时整条
  翻译请求连同 Plex 刷新一起挂死；本地已在 `translate/googlefree` 加 8s 超时客户端
  （保留 `http.DefaultTransport`，`fetch.InstallDefaultTransport()` 的代理选择继续生效）。
- 发版：`VERSION` 4.1.1 → 4.1.2；新建 `notes/4.1.2.md`；`verify v4.1.2` 通过；
  commit `02bcec3`（chore(release): v4.1.2）→ tag `v4.1.2` → push mine main + tag。
  本轮无上游摘取、无新功能，按补丁版走三点式 tag。
- CI（tag `v4.1.2`）：`Publish Docker Image` 与 `Release` 全绿；main push 的 CodeQL/Linter/Test
  与 `:dev` 镜像构建也全绿。
- GHCR manifest 直查（`Accept: manifest.list.v2+json`）：`:v4.1.2` 与 `:latest` 同 digest
  `sha256:a77073c4…`，mediaType 为 `vnd.docker.distribution.manifest.list.v2+json`
  （非 OCI index，DSM 6 / Docker 18.09 可拉）；子清单 amd64 `94ec1921…`、arm64 `2e2f7a83…`。
  取 registry token 需先 `GET /token?scope=repository:…:pull`（PAT 直接 Basic 认证会 401）。
- Release `v4.1.2` 12 资产（Linux amd64/arm64 二进制包 + 镜像离线包 + sha256、两个 exe、
  docker-compose.yml、INSTALL.md）；`docker-compose.yml` 内镜像已指向 `:v4.1.2`。
  下载 amd64 离线镜像包本地核对 sha256 `ee174307…` 与资产一致，`manifest.json` 的
  RepoTags 为 `metatube-server-ltx:v4.1.2`。
- NAS 侧：`saya` 无 docker.sock 权限、无免密 sudo、Docker 守护进程未开 TCP 2375/2376、
  浏览器操控默认关闭 → 无法代为 pull/重建。改为离线包 + 一次性脚本：
  `/volume1/docker/metatube/metatube-server-4.1.2-linux-amd64.tar.gz`（sha256 已核）与
  `update-4.1.2.sh` 已上传（NAS 上 `sh -n` 通过）。脚本默认只打印按旧容器 `docker inspect`
  还原出的 `docker run`，`APPLY=1` 才执行；带安全闸（privileged/自定义 user/cap-add/设备/卷类型
  不符即停手），旧容器改名 `metatube-old` 保留，失败自动回滚。
- 当前线上版本：`:8080/v1/status` 报 `v4.1.1-35b04de…`，即容器仍是 v4.1.1，待重建。

## 2026-12-13 12:50 · WorkBuddy · v4.1.3：provider 多域名（FANZA reviews 恢复）

- 触发：复审发现 FANZA 条目长期拿不到评论 —— 插件带 `homepage` 调 `/v1/reviews`，server 用
  `GetMovieProviderByURL` 按 hostname 反查，FANZA 下发的主页是 `video.dmm.co.jp`，注册表只有
  `www.dmm.co.jp`，恒定 `404 provider not found`，插件 `keeping existing` 后观众评分永远为空。
  上游 2025-08 的 graphql video api 换域名后（v4.1 起）就一直存在，非这两天引入。
- 方案（B，用户选定）：新增可选接口 `provider.MultiHostProvider`（`ExtraHostnames() []string`），
  `engine.initActorProviders`/`initMovieProviders` 把额外 host 一并注册进 host→providers 表，
  按 provider 去重；FANZA 声明 `video.dmm.co.jp`。单域名 provider 零改动。
  否掉方案 A（`route/review.go` 在 404 时回退 `uri.AsProviderID()`）：只修 reviews 一条路，
  movie info 的 URL 反查、其它 provider 的同类问题依旧。
- 验证：`engine/init_test.go` 反向验证（stash 修复 → FAIL `provider not found`；恢复 → PASS）；
  `go build ./...`、`go vet`、离线单测、`version.sh verify v4.1.3` 全过。
  本地起 server 实测 `/v1/reviews/FANZA/mida00893?homepage=<video 域>` 404→200，返回 1 条真实
  日文评论（score 5）；`<www 域>` 同 200 同字节；线上 v4.1.2 对照仍 404。
- 版本：`VERSION` 4.1.2 → 4.1.3，新建 `notes/4.1.3.md`；提交 `36f99a4` + `f389a59`。
- **未 push、未打 tag、未发版**（等用户确认）；NAS 仍跑 v4.1.2。
- 环境备注：会话沙箱里 127.0.0.1:7897/7898 不可直连（curl 能通是透明代理劫持），
  本地 server 只能靠直连出网；需要真代理时只能上 NAS 验证。

## 2026-12-13 13:05 · WorkBuddy · v4.1.3 发布与核验（镜像由用户自取）

- 用户确认发版但「镜像我自己拉取」，故未做离线镜像包，也不接手 NAS pull/重建。
- push：`mine/main` `699f26f..2b1b503` + tag `v4.1.3`（三点式补丁 tag）。
- CI 全 success：CodeQL / Test / Linter（main）、`Release (metatube-server-ltx)`、
  `Publish Docker Image` ×2（tag `:v4.1.3` 与 main `:dev`）。
- Release `v4.1.3`：12 资产（amd64/arm64 bin 包 + 镜像离线包 + sha256、两个 exe、
  docker-compose.yml、INSTALL.md），正文「本轮改动」= `notes/4.1.3.md`。
- GHCR：`:v4.1.3` 与 `:latest` 同 digest `sha256:011f2909…`，mediaType
  `vnd.docker.distribution.manifest.list.v2+json`（非 OCI index，DSM 6 / Docker 20.10 可拉）；
  子清单 linux/amd64 `ab3f6d1a…`、linux/arm64 `0fd7fc6f…`。
- 现状：NAS 容器仍是 v4.1.2，用户自行 pull `:v4.1.3` 重建后即生效。
- 观察（非本轮引入）：Release 正文把 `notes/*.md` 顶部的 HTML 注释模板原样拼进去了，
  v4.1.1 就有；改 `release.yml` 剥离注释即可，留待下次发版一并处理。
- 另：上一轮 `699f26f` 的 Test 曾因 `TestFC2DB_SearchMovie: no results returned` 失败一次，
  本轮同套测试通过 → 联网 flaky，非回归。
