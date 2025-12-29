# ⏱️ WAKA TIME CAPSULE

```text
  _      __      __           _______ _                 
 | | /| / /___ _/ /_____ _   /_  __ /(_)___ ___  ___    
 | |/ |/ / __ `/ //_/ __ `/    / /  / / __ `__ \/ _ \   
 |  /|  / /_/ / ,< / /_/ /    / /  / / / / / / /  __/   
 |__/|_/\__,_/_/|_|\__,_/    /_/  /_/_/ /_/ /_/\___/    
    ______                     __     
   / ____/___ _____  ________  / /__  
  / /   / __ `/ __ \/ ___/ _ \/ / _ \ 
 / /___/ /_/ / /_/ (__  )  __/ /  __/ 
 \____/\__,_/ .___/____/\___/_/\___/  
           /_/                        
```

<div align="center">

[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![SQLite](https://img.shields.io/badge/SQLite-07405E?style=for-the-badge&logo=sqlite&logoColor=white)](https://www.sqlite.org/)
[![WakaTime](https://img.shields.io/badge/WakaTime-0477BD?style=for-the-badge&logo=wakatime&logoColor=white)](https://wakatime.com/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg?style=for-the-badge)](LICENSE)

**"Backup your coding odyssey, one heartbeat at a time."**
备份你的编程史诗，记录每一刻心跳。

[Installation](#installation) • [Usage](#usage) • [Features](#features) • [Tech Stack](#tech-stack)

</div>

---

## ⚡ What is WakaTimeCapsule?

**WakaTimeCapsule** 是一个用 Go 编写的轻量级工具，旨在将你的 WakaTime 编程统计数据本地化。它每天自动抓取你的编码摘要，并将其永久封存在本地 SQLite 数据库中。

**不只是数据，这是你作为开发者的生命足迹。**

## 🚀 Features

- **📦 Personal Coding Archive**: 自动抓取每日 `Grand Total` 和 `Languages` 细分数据。
- **💾 SQLite Persistent Storage**: 本地化存储，摆脱第三方服务的历史限制，数据永远属于你。
- **⏱️ Smart Sync**: 增量备份，确保数据的完整性与一致性。
- **📊 Developer Insights**: 为未来的数据可视化提供坚实的结构化原始资料。

## 📦 Installation

### 1. 克隆项目
```bash
git clone https://github.com/SaintFore/WakaTimeCapsule.git
cd WakaTimeCapsule
```

### 2. 配置环境变量
在根目录下创建 `.env` 文件：
```env
WAKA_TIME_API=your_wakatime_api_key
```

### 3. 构建并运行
```bash
go build -o waka-capsule
./waka-capsule
```

## 💻 Usage

1.  **获取 API Key**: 从 [WakaTime Settings](https://wakatime.com/settings/api-key) 获取你的密钥。
2.  **执行备份**: 运行程序，它会自动获取昨天的统计信息并存入 `data/` 目录下的数据库。
3.  **定时任务 (推荐)**: 配合 `crontab` 每日凌晨运行，实现自动存档。

```bash
# 示例：每天凌晨 1 点运行
0 1 * * * /path/to/waka-capsule
```

## 🛠️ Tech Stack

- **Language**: Go (Golang)
- **Database**: SQLite3
- **Dependencies**: `github.com/joho/godotenv`, `github.com/mattn/go-sqlite3`

---

<div align="center">
Created with ⏱️ by <a href="https://github.com/SaintFore">SaintFore</a>
</div>
