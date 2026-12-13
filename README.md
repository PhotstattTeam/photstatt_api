# ConsiliumOus 后端项目
目前主要使用 Go 和 Gin 开发后端，数据库使用 GORM 来操作。
这个后端主要负责用户登录、项目管理、Issue 管理、计划安排、个人计划等功能，
应该要和李小弟的Web 前端、和卓老弟移动端进行对接。

特别说明：
本人负责写cmd，ai负责搭建外围模块

一、使用的技术

目前项目使用的技术如下：

| 技术 | 说明 |
| --- | --- |
| Go | 后端开发语言 |
| Gin | Web 框架，用来处理 HTTP 请求 |
| GORM | ORM 框架，用来操作数据库 |
| SQLite | 本地开发时使用的数据库（默认） |
| PostgreSQL | 部署时使用的数据库，通过环境变量切换 |
| JWT | 用户登录认证（access + refresh 双令牌） |
| bcrypt | 对用户密码进行加密存储 |
| Swagger/OpenAPI | 自动生成的接口文档 |
| go test | 单元测试 |

 数据库选择

本地开发默认使用 SQLite，不需要额外安装 PostgreSQL 或 Docker，只要一个数据库文件就能跑起来，比较方便。

部署时通过环境变量切到 PostgreSQL（已接入 postgres 驱动）：

```env
DB_DRIVER=postgres
DB_DSN=host=localhost user=postgres password=postgres dbname=consiliumous port=5432 sslmode=disable
```

使用 GORM 操作数据库，切换驱动时业务代码基本不用改，只改连接配置即可。

表结构放在 `internal/model/models.go` 中，项目启动时通过 GORM 的 AutoMigrate 自动创建和更新表；内置角色/权限等「只执行一次」的版本化变更放在 `internal/database/migrations.go`，启动时自动按顺序执行。

 二、怎么运行项目

首先进入后端项目目录。

第一次运行时，先执行：

```bash
go mod tidy
```

这个命令主要用来下载和整理项目需要的依赖。

然后启动项目：

```bash
go run ./cmd/server
```

默认使用 8081 端口。

第一次启动时，会在当前目录下生成 `consiliumous.db` 数据库文件，同时自动创建需要的数据表。

启动后可访问 Swagger 接口文档：

```text
http://localhost:8081/swagger/index.html
```

运行单元测试：

```bash
go test ./...
```

如需本地演示数据，启动前设置 `SEED_DEMO=true`，会写入一个演示账号（demo@example.com / demo123456）及示例个人计划。

三、目前已经实现的功能

目前后端已经完成了 PRD 第一版中规划的大部分功能，下面简单记录一下已经做好的接口。

1. 基础接口

| 请求方式 | 接口 | 作用 |
| --- | --- | --- |
| GET | `/health` | 检查服务是否正常 |
| GET | `/version` | 查看当前版本 |

2. 用户登录和注册

| 请求方式 | 接口 | 作用 |
| --- | --- | --- |
| POST | `/api/auth/register` | 用户注册，成功后返回令牌对 |
| POST | `/api/auth/login` | 用户登录，成功后返回令牌对 |
| POST | `/api/auth/refresh` | 用 refresh token 换取新的令牌对 |
| POST | `/api/auth/logout` | 登出，使 access token 失效并吊销 refresh token |
| GET | `/api/me` | 获取当前登录用户的信息 |
| GET | `/api/users/search?q=` | 根据姓名或邮箱搜索用户 |

登录后使用 JWT 进行身份验证：返回短时 `access_token`（默认 15 分钟，带版本号）+ 长时 `refresh_token`（默认 7 天，落库只存哈希）。access token 过期后用 refresh 接口换取新令牌对；登出会递增 token 版本号，使该用户所有已签发的 access token 立即失效。

3. 项目管理

目前实现了项目创建、查询、成员管理和项目归档等功能。

| 请求方式 | 接口 | 作用 |
| --- | --- | --- |
| POST | `/api/projects` | 创建项目，创建者自动成为项目管理员 |
| GET | `/api/projects` | 获取自己参与的项目 |
| GET | `/api/projects/:id` | 获取项目详情 |
| GET | `/api/projects/:id/members` | 获取项目成员 |
| POST | `/api/projects/:id/members` | 添加项目成员 |
| DELETE | `/api/projects/:id/members/:userId` | 移除项目成员 |
| POST | `/api/projects/:id/admins/:userId/revoke?successor_id=` | 撤销管理员，可以同时指定接替者 |
| POST | `/api/projects/:id/archive` | 归档项目 |
| POST | `/api/projects/:id/unarchive` | 取消归档 |
| DELETE | `/api/projects/:id` | 删除项目，仅系统管理员可以操作 |

这里有一个需要注意的地方：项目管理员只能管理自己负责的项目，不能管理其他项目。

另外，项目必须至少保留一名管理员，不能把最后一名管理员直接撤销。

4. 子项目管理

一个项目下面可以创建子项目，目前限制最多两级。

比如一个软件项目，可以分成后端、前端、移动端等子项目。

| 请求方式 | 接口 | 作用 |
| --- | --- | --- |
| GET | `/api/projects/:id/subprojects` | 获取子项目列表 |
| POST | `/api/projects/:id/subprojects` | 创建子项目 |
| PUT | `/api/projects/:id/subprojects/:spId` | 修改子项目 |
| DELETE | `/api/projects/:id/subprojects/:spId` | 删除子项目 |

创建子项目时，如果 `parent_id` 为空，就是一级子项目；如果填写了一级子项目的 ID，就会创建在它下面。

目前如果子项目下面还有 Issue，就不允许直接删除。

5. Issue 管理

Issue 主要用来记录项目中需要处理的问题，例如 Bug、需求和优化事项。

目前实现的功能包括：

- 新建 Issue
- 查看 Issue 详情
- 修改和删除 Issue
- Issue 类型和优先级管理
- Issue 状态修改
- Issue 评论
- Issue 列表筛选

相关接口：

| 请求方式 | 接口 | 作用 |
| --- | --- | --- |
| GET | `/api/projects/:id/issues` | 获取 Issue 列表 |
| POST | `/api/projects/:id/issues` | 新建 Issue |
| GET | `/api/projects/:id/issues/:issueId` | 查看 Issue 详情 |
| PUT | `/api/projects/:id/issues/:issueId` | 修改 Issue |
| DELETE | `/api/projects/:id/issues/:issueId` | 删除 Issue |
| POST | `/api/projects/:id/issues/:issueId/status` | 关闭或拒绝 Issue |
| POST | `/api/projects/:id/issues/:issueId/comments` | 添加评论 |
| GET | `/api/projects/:id/issues/:issueId/comments` | 查看评论 |

Issue 列表支持根据以下条件进行筛选：

- 状态
- 类型
- 优先级
- 所属子项目
- 提出人
- 关键词
- 排序方式

默认只显示待处理的 Issue，如果想查看全部，可以使用 `status=all`。

6. Issue 排期和计划管理

这个部分是整个项目比较重要的功能。

管理员可以从 Issue 列表中选择需要处理的问题，然后进行排期，系统会根据选择的 Issue 创建对应的计划。

例如选择了 3 个 Issue，排期后就会生成 3 个计划，每个计划可以单独设置负责人和开始、结束时间。

目前实现的接口：

| 请求方式 | 接口 | 作用 |
| --- | --- | --- |
| POST | `/api/projects/:id/schedule` | 批量排期 |
| GET | `/api/projects/:id/plans` | 获取计划列表 |
| POST | `/api/projects/:id/plans` | 直接创建计划 |
| GET | `/api/projects/:id/plans/:planId` | 查看计划详情 |
| PUT | `/api/projects/:id/plans/:planId` | 修改计划 |
| PUT | `/api/projects/:id/plans/:planId/owner` | 修改计划负责人 |
| PUT | `/api/projects/:id/plans/:planId/issue` | 修改计划关联的 Issue |
| DELETE | `/api/projects/:id/plans/:planId/issue` | 解除 Issue 关联 |
| PATCH | `/api/projects/:id/plans/:planId/state` | 修改计划状态和进度 |
| POST | `/api/projects/:id/plans/:planId/progress/restore-auto` | 恢复自动计算进度 |
| POST | `/api/projects/:id/plans/:planId/cancel` | 取消计划 |
| DELETE | `/api/projects/:id/plans/:planId` | 删除计划 |

这里有一个特殊的处理：

一个 Issue 可以对应多个计划，不是一个 Issue 只能创建一个计划。

如果一个 Issue 对应的所有计划都被删除或取消，并且没有其他存活计划，Issue 就会重新变成待处理状态。

这个操作会在数据库事务中完成，尽量避免出现数据不一致的问题。

7. 计划任务管理

一个计划下面可以继续拆分成多个任务，每个任务可以设置自己的负责人。

目前支持：

- 查看任务列表
- 新增任务
- 修改任务
- 删除任务
- 修改任务状态

相关接口：

| 请求方式 | 接口 | 作用 |
| --- | --- | --- |
| GET | `/api/projects/:id/plans/:planId/tasks` | 获取任务列表 |
| POST | `/api/projects/:id/plans/:planId/tasks` | 新建任务 |
| PUT | `/api/projects/:id/plans/:planId/tasks/:taskId` | 修改任务 |
| DELETE | `/api/projects/:id/plans/:planId/tasks/:taskId` | 删除任务 |
| PATCH | `/api/projects/:id/plans/:planId/tasks/:taskId/status` | 修改任务状态 |

计划进度也做了一些处理。

如果计划下面有任务，默认根据已经完成的任务数量计算进度。

例如一共有 5 个任务，完成了 2 个，那么进度就是 40%。

如果负责人手动修改过进度，后续任务状态变化就不会自动修改进度，只有点击恢复自动计算后才会重新按照任务完成情况计算。

### 8. 甘特图和思维导图数据接口

目前后端已经提供了项目思维导图需要的数据接口：

```http
GET /api/projects/:id/mindmap
```

数据结构主要是：

```text
项目
 └── 子项目
      └── 计划
           └── 任务
```

同时，计划和 Issue 列表都支持通过 `from` 和 `to` 参数筛选时间范围，后续前端可以用这些数据实现甘特图。

甘特图和思维导图的实际展示由前端负责。

9. 个人计划

除了项目管理员分配的计划，用户也可以自己创建个人计划。

个人计划和项目计划是分开的，普通用户只能查看和修改自己的个人计划。

目前实现的接口：

| 请求方式 | 接口 | 作用 |
| --- | --- | --- |
| GET | `/api/me/plans` | 获取我的个人计划 |
| POST | `/api/me/plans` | 创建个人计划 |
| GET | `/api/me/plans/:planId` | 查看个人计划 |
| PUT | `/api/me/plans/:planId` | 修改个人计划 |
| DELETE | `/api/me/plans/:planId` | 删除个人计划 |
| PATCH | `/api/me/plans/:planId/state` | 修改计划状态和进度 |
| GET | `/api/me/assigned-plans` | 获取分配给我的项目计划 |

个人计划还可以放进不同的计划组，例如日常计划、学习计划等。

相关接口：

```http
GET    /api/me/plan-groups
POST   /api/me/plan-groups
PUT    /api/me/plan-groups
DELETE /api/me/plan-groups
```

另外还做了用户偏好设置，用来记录虚拟项目计划组的折叠和排序状态。

```http
GET /api/me/preferences
PUT /api/me/preferences/:key
```

这里的项目计划组不是真正存储在数据库中的计划组，而是根据当前用户被分配的项目计划动态生成的。

10. 移动端同步

移动端有一个离线使用的功能。

在没有绑定后端地址时，用户只能使用个人计划功能，数据保存在本地。

绑定后端并登录后，可以选择把本地的个人计划上传到服务器。

目前实现了两个接口：

| 请求方式 | 接口 | 作用 |
| --- | --- | --- |
| POST | `/api/sync/plans` | 批量上传个人计划 |
| POST | `/api/sync/bind` | 记录后端绑定操作 |

同步时主要处理了以下问题：

- 使用 `client_id` 判断是不是重复上传。
- 使用 `last_synced_at` 检查本地和云端是否存在冲突。
- 如果有冲突，可以选择保留本地、保留云端或者另存为新计划。
- 默认使用另存为新计划，尽量避免数据丢失。

11. 系统管理员

系统管理员是整个系统中权限最高的用户。

目前通过环境变量指定系统管理员邮箱：

```env
SYSTEM_ADMIN_EMAIL=admin@example.com
SYSTEM_ADMIN_PASSWORD=your_password
```

系统启动时会根据配置初始化系统管理员。

系统管理员可以管理所有项目，也可以查看和修改其他用户的个人计划。

目前提供了以下接口：

| 请求方式 | 接口 | 作用 |
| --- | --- | --- |
| GET | `/api/admin/users/:userId/plans` | 查看指定用户的个人计划 |
| PUT | `/api/admin/users/:userId/plans/:planId` | 修改指定用户的个人计划 |
| DELETE | `/api/admin/users/:userId/plans/:planId` | 删除指定用户的个人计划 |

系统管理员查看或修改其他人的个人计划时，需要记录操作日志。

四、项目目录结构

目前后端目录大致如下：

```text
backend/
│
├── cmd/
│   └── server/           # 程序启动入口
│
├── internal/
│   ├── config/           # 配置文件加载
│   ├── database/         # 数据库连接和初始化
│   ├── model/            # 数据库表对应的结构体
│   ├── auth/             # JWT 和密码处理
│   ├── middleware/       # 登录验证、跨域等中间件
│   ├── service/          # 业务逻辑和权限判断
│   ├── handler/          # 接收和处理 HTTP 请求
│   └── router/           # 接口路由注册
│
├── go.mod
├── go.sum
└── README.md
```

目前把 HTTP 请求处理、业务逻辑和数据库模型分开放置，这样后面增加功能时会比较方便。

五、目前项目开发进度

根据第一版 PRD，目前后端已经完成了以下功能：

- [x] 用户注册和登录
- [x] JWT 身份验证（access + refresh 双令牌）
- [x] 令牌刷新与登出
- [x] PostgreSQL 接入（可切换，本地默认 SQLite）
- [x] RBAC 权限（角色 → 权限点）
- [x] 版本化迁移与演示种子数据
- [x] Swagger/OpenAPI 接口文档
- [x] 单元测试（auth / RBAC）
- [x] 项目管理
- [x] 子项目管理
- [x] 项目成员管理
- [x] 项目管理员管理
- [x] 项目归档和删除
- [x] Issue 池
- [x] Issue 评论
- [x] Issue 批量排期
- [x] 项目计划管理
- [x] 计划任务管理
- [x] 计划进度管理
- [x] 个人计划
- [x] 个人计划组
- [x] 项目思维导图数据接口
- [x] 移动端批量同步接口
- [x] 操作审计
- [x] 健康检查和版本接口

目前主要还是先把 PRD 第一版需要的后端功能做出来，后面还需要继续进行前后端联调、接口测试和实际部署测试。

后续版本可能会增加计划依赖、审批流程、多级子项目、甘特图进度条等功能，这些暂时不属于第一版的开发范围。
