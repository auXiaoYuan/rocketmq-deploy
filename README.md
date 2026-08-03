# rocketmq-docker-cluster

用于个人学习和功能验证的 Apache RocketMQ 5.x Docker Compose 部署项目。
项目固定使用 RocketMQ `5.4.0`，默认运行单 NameServer、单 Master Broker 和
独立 Cluster 模式 Proxy；Dashboard 按需启动。

> 本项目是面向 4 核 4 GiB 小规格主机和低流量场景的单 Broker 部署，不提供
> Broker 副本、自动切主或宿主机故障容灾能力，不应作为生产高可用方案。

## 组件拓扑

```text
                         Docker network: rocketmq

                    +--------------------------+
                    | namesrv:9876             |
                    +------------+-------------+
                                 |
                    +------------v-------------+
                    | broker-master            |
                    | broker-a / id=0           |
                    | ASYNC_MASTER              |
                    +------------+-------------+
                                 |
                         +--------v--------+
 RocketMQ 5.x clients -->| proxy           |
                         | Cluster mode     |
                         | 8080 / 8081      |
                         +-----------------+

                   Optional profile: dashboard

 Browser ---------------> dashboard:8080
```

## 组件说明

| 服务 | 说明 |
| --- | --- |
| `namesrv` | 单节点 NameServer，按可扩展集群节点组织 |
| `broker-master` | `broker-a` Master，`brokerId=0`，单 Broker 异步刷盘 |
| `proxy` | RocketMQ 5.x 独立 Proxy，使用 Cluster 模式 |
| `dashboard` | 按需启动的 RocketMQ 可视化管理界面 |

不部署 Slave 和 Controller。当前部署优先控制 4 GiB 主机的内存占用，不提供
Broker 副本和自动切主。

暂不部署 Exporter、Prometheus、Grafana。

## 端口映射

| 组件 | 容器端口 | 宿主机端口 | 用途 |
| --- | ---: | ---: | --- |
| NameServer | 9876 | 62876 | 路由发现 |
| Broker Master | 10909 | 60909 | VIP 通道 |
| Broker Master | 10911 | 60911 | Remoting |
| Proxy | 8080 | 62080 | Remoting |
| Proxy | 8081 | 62081 | gRPC |
| Dashboard（按需） | 8080 | 61080 | Web 管理界面 |

所有宿主机端口均以 `6` 开头。最初建议的 `69876`、`68080`、`68081`
超过 TCP/UDP 端口最大值 `65535`，因此分别调整为 `62876`、`62080`、
`62081`。

## 环境要求

- 64 位 Linux；本文以 CentOS Stream 9 为例
- Git
- Docker Engine
- Docker Compose v2 插件，命令为 `docker compose`
- 建议至少 2 核 CPU、4 GiB 物理内存和 40 GB 数据磁盘
- 能访问 GitHub、Docker Hub 和 Docker 官方 RPM 仓库

> CentOS 7 已停止维护，不建议继续用于新部署。Docker 官方当前支持仍在维护的
> CentOS Stream 9/10。RocketMQ、Proxy 和 Dashboard 均运行在容器中，宿主机
> 不需要单独安装 JDK、Maven 或旧版 `docker-compose` 独立程序。

### CentOS Stream 9 环境准备

#### 1. 检查操作系统和资源

```bash
cat /etc/os-release
uname -m
free -h
df -h
```

确认操作系统为 CentOS Stream 9、CPU 架构为 `x86_64` 或 `aarch64`，并确认
内存和磁盘满足要求。

#### 2. 安装 Git 和基础工具

```bash
sudo dnf makecache
sudo dnf install -y \
  git curl ca-certificates dnf-plugins-core \
  acl policycoreutils-python-utils \
  lvm2 xfsprogs
```

其中：

- `git`：下载和更新本项目。
- `dnf-plugins-core`：提供 `dnf config-manager`。
- `acl`：提供 `setfacl`，用于同时授权宿主用户和容器 UID 3000。
- `policycoreutils-python-utils`：提供 `semanage`，用于处理 SELinux。
- `lvm2`、`xfsprogs`：用于按需创建 8G 数据卷和 1G 日志卷。

验证 Git：

```bash
git --version
```

#### 3. 安装 Docker Engine 和 Compose v2

如果主机曾安装发行版自带或旧版 Docker，请先确认现有容器和
`/var/lib/docker` 数据已经备份，再参考 Docker 官方文档移除冲突包。不要在
仍承载其他容器的主机上直接执行卸载操作。

添加 Docker 官方 CentOS 仓库：

```bash
sudo dnf config-manager --add-repo \
  https://download.docker.com/linux/centos/docker-ce.repo
```

如果下载仓库元数据时出现 `Curl error (35)`、`Connection reset by peer`，
说明当前网络无法稳定访问 `download.docker.com`。不需要卸载任何软件，可将
已生成的仓库配置切换到 Docker CE 国内镜像：

```bash
sudo sed -i \
  's#https://download.docker.com#https://mirrors.aliyun.com/docker-ce#g' \
  /etc/yum.repos.d/docker-ce.repo
sudo dnf clean all
sudo rm -rf /var/cache/dnf/docker-ce-*
sudo dnf makecache --refresh
```

确认仓库元数据可以读取：

```bash
sudo dnf --disablerepo='*' --enablerepo='docker-ce-stable' makecache
```

若阿里云镜像不可达，可将上面 `sed` 命令中的
`https://mirrors.aliyun.com/docker-ce` 替换为
`https://mirrors.tuna.tsinghua.edu.cn/docker-ce`。这些地址是 Docker CE
RPM 软件包镜像，不是 Docker Hub 容器镜像加速器。

安装 Docker Engine、CLI、containerd、Buildx 和 Compose v2 插件：

```bash
sudo dnf install -y \
  docker-ce docker-ce-cli containerd.io \
  docker-buildx-plugin docker-compose-plugin
```

仅启动本次 Docker 服务，不设置开机自动启动：

```bash
sudo systemctl start docker
```

为避免主机重启时 Docker 及配置了 `restart: unless-stopped` 的容器自动恢复，本项目
默认不执行 `systemctl enable docker`。如果此前已经设置过 Docker 开机自启，可
取消 `docker.service` 和 `docker.socket` 的自启：

```bash
sudo systemctl disable docker.service docker.socket
```

该命令只取消后续开机自启，不会停止当前正在运行的 Docker。需要立即停止时，应
先停止本项目容器，再停止 Docker：

```bash
docker compose --profile dashboard down --remove-orphans
sudo systemctl stop docker.service docker.socket
```

主机重启后需要使用 RocketMQ 时，手动启动 Docker，再进入项目启动容器：

```bash
sudo systemctl start docker
cd rocketmq-deploy
./scripts/start.sh
```

验证安装：

```bash
sudo docker version
sudo docker compose version
sudo docker run --rm hello-world
```

Docker 官方安装文档：
<https://docs.docker.com/engine/install/centos/>

#### 4. 配置普通用户执行 Docker

```bash
sudo usermod -aG docker "$USER"
```

执行后退出当前 SSH/终端会话并重新登录，再验证：

```bash
docker version
docker compose version
docker ps
```

`docker` 用户组具有接近 root 的主机权限，只应将可信用户加入该组。若不希望
授予该权限，后续 Docker 命令统一使用 `sudo docker ...`。

#### 5. 下载项目

如果云服务器无法访问 GitHub，导致 `git clone` 超时或失败，可参考第三方项目
[maxiaof/github-hosts](https://github.com/maxiaof/github-hosts) 的说明更新
GitHub Hosts，确认网络恢复后再执行以下命令。使用前应自行核对 Hosts 内容及
项目可信度。

```bash
git clone https://github.com/auXiaoYuan/rocketmq-deploy.git
cd rocketmq-deploy
chmod +x scripts/*.sh
```

确认关键文件存在：

```bash
ls -l docker-compose.yml scripts/start.sh
```

#### 6. CentOS SELinux 处理

先检查 SELinux 状态：

```bash
getenforce
```

如果返回 `Enforcing`，为项目的 bind mount 目录持久化设置容器文件标签：

```bash
PROJECT_DIR="$(pwd -P)"
sudo semanage fcontext -a -t container_file_t "${PROJECT_DIR}/conf(/.*)?"
sudo semanage fcontext -a -t container_file_t "${PROJECT_DIR}/data(/.*)?"
sudo semanage fcontext -a -t container_file_t "${PROJECT_DIR}/logs(/.*)?"
sudo restorecon -Rv conf data logs
```

如果 `semanage` 提示规则已存在，将对应命令中的 `-a` 改为 `-m`。不要通过关闭
SELinux 规避权限问题。

#### 7. 按需开放防火墙

仅本机访问时不需要开放防火墙。需要从局域网访问时，只开放实际使用的端口：

```bash
for port in 61080 62080 62081 62876; do
  sudo firewall-cmd --permanent --add-port="${port}/tcp"
done
sudo firewall-cmd --reload
```

Broker 的 `60909/60911` 默认不建议暴露给不可信网络。优先让 RocketMQ 5.x
客户端通过 Proxy `62081` 访问。

RocketMQ 官方镜像通常以 UID/GID `3000` 运行。Linux 宿主机如果出现
`Permission denied`，建议用 ACL 同时授权当前用户和容器用户：

```bash
sudo setfacl -R -m u:"$(id -u)":rwx,u:3000:rwx data logs
sudo setfacl -R -d -m u:"$(id -u)":rwx,u:3000:rwx data logs
```

macOS/Windows Docker Desktop 通常不需要执行该操作。不要为方便直接给目录
设置全局 `777` 权限。

## 约 10G 磁盘预算

本项目按 40G 小磁盘主机设计以下 RocketMQ 存储预算：

| 类型 | 目标硬上限 | 说明 |
| --- | ---: | --- |
| `data/` | 8G | Master 的消息、消费队列及索引总和 |
| `logs/` | 1G | NameServer、Broker、Proxy、Dashboard 文件日志总和 |
| Docker 标准输出及运行开销 | 约 1G | Compose 日志轮转、容器元数据和波动空间 |

Broker 使用以下容量控制参数：

- 消息最长保留 12 小时；磁盘压力较大时会提前删除旧消息。
- 每天 `00/04/08/12/16/20` 点检查过期文件。
- CommitLog 单文件为 256MiB，降低删除粒度和空文件占用。
- 数据盘使用率达到 75% 开始回收，80% 强制清理，85% 标记磁盘风险。
- 缩小消息索引槽位和索引条目数量，降低每个 Broker 的索引文件占用。

当前只有一个 Master，不存在副本数据。8G 仍是整个 RocketMQ 存储目录的上限，
其中还包含消费队列、索引和检查点，不能全部视为 CommitLog 业务消息容量。

### 硬上限要求

RocketMQ 的清理参数不是目录配额。若 `data/` 和 `logs/` 仍位于普通 40G 根
文件系统中，只能尽量降低占用，不能严格保证不超过 10G。

Linux 部署时，建议由宿主机管理员：

1. 创建一个 8G 的独立文件系统或 LVM LV，并挂载到本项目的 `data/`。
2. 创建一个 1G 的独立文件系统或 LVM LV，并挂载到本项目的 `logs/`。
3. 将两个挂载写入 `/etc/fstab`，确保重启后仍然生效。
4. 保证容器 UID/GID `3000` 和当前运维用户都有读写权限。

应优先使用独立文件系统，而不是仅使用父文件系统的目录配额。独立文件系统能让
RocketMQ 通过 `statfs` 正确感知 8G 容量，从而使 75%/80%/85% 水位生效。

挂载完成后检查：

```bash
findmnt data logs
df -h data logs
du -sh data logs
```

预期 `data/` 对应约 8G 文件系统，`logs/` 对应约 1G 文件系统。首次部署和日常
运行中都应监控这两个目录；硬配额用于兜底，不能替代磁盘告警。

### 日志限制

- RocketMQ 服务日志单文件限制为 5MiB，每类日志仅保留 1 个压缩归档。
- Dashboard 日志单文件限制为 10MiB，保留 2 个压缩归档。
- 每个容器的 Docker `json-file` 日志限制为 10MiB × 3，并压缩历史文件。
- `logs/` 的 1G 独立文件系统是所有应用文件日志的最终硬上限。

## Docker Hub 超时时准备镜像

如果服务器直连 `registry-1.docker.io` 超时，可以通过 DaoCloud 公共代理下载
RocketMQ 和 Dashboard 镜像，再为它们添加 Compose 使用的标准镜像标签：

```bash
docker pull m.daocloud.io/docker.io/apache/rocketmq:5.4.0 && \
docker tag \
  m.daocloud.io/docker.io/apache/rocketmq:5.4.0 \
  apache/rocketmq:5.4.0 && \
docker pull m.daocloud.io/docker.io/apacherocketmq/rocketmq-dashboard:latest && \
docker tag \
  m.daocloud.io/docker.io/apacherocketmq/rocketmq-dashboard:latest \
  apacherocketmq/rocketmq-dashboard:latest
```

`docker pull` 通过代理下载镜像，`docker tag` 只增加本地名称引用，不会复制镜像
数据。这组命令只准备镜像，不会启动容器。DaoCloud 是第三方公共代理，可能存在
限流或可用性波动；镜像准备完成后可用以下命令确认：

```bash
docker image inspect \
  apache/rocketmq:5.4.0 \
  apacherocketmq/rocketmq-dashboard:latest >/dev/null && \
echo "镜像准备完成"
```

## 启动

进入项目目录：

```bash
cd rocketmq-deploy
```

确认脚本具有执行权限：

```bash
chmod +x scripts/*.sh
```

可以直接使用 Compose 启动。如果本地没有所需镜像，Compose 会尝试从
Docker Hub 拉取：

```bash
docker compose up -d --remove-orphans
```

如果已经通过上一节的 DaoCloud 命令准备好本地镜像，并且不希望 Compose 再访问
Docker Hub，使用：

```bash
docker compose up -d --remove-orphans --pull never
```

也可以执行启动脚本。脚本会使用已有本地镜像，仅在本地缺少镜像时尝试拉取：

```bash
./scripts/start.sh
```

以上命令默认只启动 NameServer、Master Broker 和 Proxy。需要 Dashboard 时执行：

```bash
docker compose --profile dashboard up -d
```

如果 Dashboard 镜像已经通过 DaoCloud 准备完成，也可以禁止再次拉取：

```bash
docker compose --profile dashboard up -d --pull never
```

停止 Dashboard 但保留默认服务：

```bash
docker compose --profile dashboard stop dashboard
```

## 查看状态和日志

```bash
./scripts/status.sh
./scripts/logs.sh
./scripts/logs.sh broker-master
./scripts/logs.sh proxy
docker compose --profile dashboard logs -f --tail=200 dashboard
```

也可以直接执行：

```bash
docker compose ps
docker compose logs -f --tail=200
```

## 连接地址

- Dashboard（启用 profile 后）：<http://localhost:61080>
- Proxy gRPC：`localhost:62081`
- Proxy Remoting：`localhost:62080`
- NameServer：`localhost:62876`

从局域网其他机器访问时，将 `localhost` 替换为 Docker 宿主机的局域网 IP，
并确保防火墙允许对应的 `6xxxx` 端口。

## 基础验证

先确认三个默认容器均为运行状态：

```bash
./scripts/status.sh
```

查看 Broker 是否已向 NameServer 注册：

```bash
docker compose exec broker-master \
  sh mqadmin clusterList -n namesrv:9876
```

创建测试 Topic：

```bash
docker compose exec broker-master \
  sh mqadmin updateTopic -n namesrv:9876 -c DefaultCluster -t TestTopic \
  -r 8 -w 8 -p 6
```

使用 RocketMQ 5.x 客户端时，Endpoint 配置为 `localhost:62081`。局域网客户端
使用 `<宿主机IP>:62081`。启用 Dashboard profile 后，可通过 Dashboard 查看
集群、Topic 和消费者状态。

其中 `-r 8 -w 8 -p 6` 分别表示读队列数、写队列数和读写权限。若 Consumer
报 `ProxyException: no readable queue`，通常是 Topic 没有可读队列或权限不是
读写，需要重新用上面的参数创建或更新 Topic。

## Go 收发消息示例

仓库提供两个最小 Go 示例：

- `producer_demo/`：向 `heyuan_helios_personal` 发送一条普通消息。
- `consumer_demo/`：持续消费该 Topic，打印消息并 ACK。

示例使用 Apache RocketMQ 5.x gRPC Go SDK，默认连接 `localhost:62081`，要求
Go 1.24 或更高版本。若在其他机器上运行示例，需要通过
`ROCKETMQ_ENDPOINT=<Docker宿主机IP>:62081` 指定 RocketMQ Proxy gRPC 地址。
运行示例的机器必须能访问服务器 `62081/TCP`；云安全组和主机防火墙应只对实际
客户端 IP 放行该端口，不要向整个公网开放。

Consumer 默认使用消费者组 `heyuan_helios_personal_demo_consumer`，也可以通过
`ROCKETMQ_CONSUMER_GROUP` 覆盖。同一消费者组的多个 Consumer 会共同分摊消息，
不同消费者组各自维护消费进度并分别消费 Topic。RocketMQ 5.x 已废弃 Producer
Group，当前 gRPC Go SDK 也没有 Producer Group 配置项，因此 Producer 只需配置
Endpoint 和 Topic。

首次运行 Go 示例前，先显式创建 Topic 和消费者组，避免 Consumer 侧出现
`no readable queue`：

```bash
docker compose exec broker-master sh mqadmin updateTopic \
  -n namesrv:9876 \
  -c DefaultCluster \
  -t heyuan_helios_personal \
  -r 8 \
  -w 8 \
  -p 6
```

```bash
docker compose exec broker-master sh mqadmin updateSubGroup \
  -n namesrv:9876 \
  -c DefaultCluster \
  -g heyuan_helios_personal_demo_consumer
```

如果刚更新过 Topic 或 Proxy 配置，可以重启 Proxy 刷新路由缓存：

```bash
docker compose restart proxy
```

先在一个终端启动 Consumer：

```bash
cd consumer_demo
go run .
```

Consumer 会持续等待消息，按 `Ctrl+C` 停止。再在另一个终端发送一条消息：

```bash
cd producer_demo
go run .
```

Producer 成功后会打印 `message_id`，Consumer 会打印消息正文和 ACK 结果。可以
通过环境变量覆盖默认配置：

```bash
ROCKETMQ_ENDPOINT=<Docker宿主机IP>:62081 \
ROCKETMQ_TOPIC=heyuan_helios_personal \
ROCKETMQ_MESSAGE="hello rocketmq" \
go run .
```

```bash
ROCKETMQ_ENDPOINT=<Docker宿主机IP>:62081 \
ROCKETMQ_TOPIC=heyuan_helios_personal \
ROCKETMQ_CONSUMER_GROUP=heyuan_helios_personal_demo_consumer \
go run .
```

Consumer 收到并 ACK 消息后，后续空轮询可能打印 `CODE: MESSAGE_NOT_FOUND`。
这表示当前消费者组暂无新消息，不是消费失败。

当前 Proxy 的 gRPC 端口使用 TLS 和自签名证书，Go SDK 默认允许连接该证书；部署
未启用 ACL，因此示例不配置 AccessKey/SecretKey。它只适合本项目的功能验证
环境；对外网开放前应配置可信证书和 ACL，或改为通过 VPN/内网访问。

## 停止、重启和清理

停止：

```bash
./scripts/stop.sh
# 等价于
docker compose --profile dashboard down --remove-orphans
```

重启：

```bash
./scripts/restart.sh
```

重启脚本会同时移除可能正在运行的 Dashboard，随后只启动三个默认服务。需要
Dashboard 时，再次执行 `docker compose --profile dashboard up -d`。

删除容器、卷、Broker 数据和日志：

```bash
./scripts/clean.sh
```

`clean.sh` 是危险操作，必须在交互式终端输入完整的 `yes` 才会继续。它只清理
当前支持服务对应的 `data/` 和 `logs/` 叶子目录，并重建 `.gitkeep`。旧版本
遗留的 Slave 数据不会被该脚本自动删除。

`--remove-orphans` 会移除旧版 Compose 遗留的 Slave 容器，但不会删除宿主机
`data/broker-slave/` 中的历史数据。确认不再需要后，应单独备份或人工清理。

## 配置说明

### Docker 容器服务名与宿主机端口

容器之间通过 `rocketmq` 网络和服务名通信，例如 Broker 使用
`namesrv:9876`。宿主机或局域网客户端不能使用该地址，而应使用
`localhost:62876` 或 `<宿主机IP>:62876`。

### `brokerIP1` 为什么使用服务名

Master 的 `brokerIP1` 为 `broker-master`，该名称在 Compose 网络内可解析，
适合 Proxy、Dashboard 和容器内工具访问。

传统 Remoting 客户端如果直接在宿主机通过 NameServer 获取 Broker 路由，可能
无法解析这些 Docker 服务名。此时优先使用 Proxy；确实需要从容器网络外直连
Broker 时，应把 `brokerIP1` 改为客户端可访问的宿主机 IP，并重新规划端口映射。
不要写仅代表本机回环的地址。

### 4 GiB 主机内存配置

Compose 使用官方镜像支持的 `HEAP_OPTS` 覆盖默认 JVM 堆，并设置容器总内存
上限：

| 服务 | JVM 参数 | 容器内存上限 |
| --- | --- | ---: |
| NameServer | `-Xms128m -Xmx256m -Xmn64m` | 384 MiB |
| Master Broker | `-Xms512m -Xmx768m -Xmn256m -XX:MaxDirectMemorySize=256m` | 1280 MiB |
| Proxy | `-Xms256m -Xmx512m -Xmn128m -XX:MaxDirectMemorySize=128m` | 768 MiB |
| Dashboard | `-Xms128m -Xmx256m` | 384 MiB |

容器上限还要容纳 Metaspace、线程栈、JVM Native Memory 和文件页缓存，不能只按
`Xmx` 设置。运行时使用 `docker stats --no-stream`、`free -h` 和容器重启次数
观察实际占用；若出现 `OutOfMemoryError`、退出码 `137` 或 `OOMKilled=true`，
应先增加对应服务内存，而不是继续压缩 JVM。

### Proxy 配置兼容性

`conf/proxy.conf` 按 RocketMQ 5.4.0 的 `mqproxy -pc` 参数要求使用 JSON
内容，文件扩展名不影响解析。不同 RocketMQ 5.x 小版本的 Proxy 配置项可能变化。

`useEndpointPortFromRequest=true` 用于 Docker 端口映射场景。客户端从宿主机
`62081` 访问容器内 `8081` 时，Proxy 必须把客户端请求中的 `62081` 返回给 SDK；
否则 Proxy 会返回容器监听端口 `8081`，外部客户端随后连接
`<宿主机IP>:8081` 并超时。

修改 `conf/proxy.conf` 后需要重建 Proxy 容器使配置生效：

```bash
docker compose up -d --no-deps --force-recreate proxy
```

如果 Go 客户端日志显示先成功连接 `62081`，随后出现
`telemeter to <宿主机IP>:8081 failed`，说明服务器仍在运行旧配置。重建 Proxy
后再重试客户端。

如果 Proxy 因配置项不兼容启动失败：

1. 查看 `./scripts/logs.sh proxy`。
2. 优先保留 `namesrvAddr`、`grpcServerPort`、`useEndpointPortFromRequest` 和
   `remotingListenPort`。
3. 根据实际镜像版本的官方文档调整 `proxyMode` 或集群名配置。
4. 修改 `.env` 版本后同步确认镜像内配置路径和字段。

### Dashboard 无法连接 NameServer

先执行 `docker compose --profile dashboard up -d` 启动 Dashboard，然后检查：

1. 确认 `namesrv` 正常：`docker compose ps namesrv`。
2. 查看日志：`docker compose --profile dashboard logs dashboard`。
3. 确认 `conf/dashboard.properties` 中地址为 `namesrv:9876`，不是宿主机端口。
4. 确认 Dashboard 与 NameServer 都加入 `rocketmq` 网络。
5. 确认 `broker-master` 已成功注册。

## 后续生产化方向

- 部署多个 NameServer
- 部署多个 Proxy，并在前面增加负载均衡
- 增加 Broker 副本并部署到不同物理机
- 部署 Controller 集群实现自动切主
- 接入 Exporter、Prometheus 和 Grafana
- 接入集中式日志采集
- 增加 ACL、TLS、健康检查和备份策略
