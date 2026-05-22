# Scripts

本目录用于存放项目配套的 Shell / Python 辅助脚本，不放业务代码。

脚本数量不多时，直接放在 `scripts/` 根目录即可，例如：

```text
scripts/
├── README.md
├── init_db.sh
├── check_config.py
├── backup_mysql.sh
└── 20260522_repair_posts.py
```

如果后续脚本变多，再按用途拆分子目录。

## 常见用途

- 本地开发辅助脚本
- 运维辅助脚本
- 一次性补丁脚本
- 数据修复脚本
- 历史数据回填脚本
- 通用小工具脚本

## 命名建议

一次性补丁或数据修复脚本建议带日期：

```text
YYYYMMDD_脚本作用.py
YYYYMMDD_脚本作用.sh
```

例如：

```text
20260522_repair_posts.py
20260522_backfill_user_status.sh
```

通用脚本可以直接按用途命名：

```text
generate_secret.py
check_config.py
backup_mysql.sh
```

## 注意事项

- Shell 脚本使用 `.sh` 后缀。
- Python 脚本使用 `.py` 后缀。
- 不要在脚本里硬编码生产环境密码、token、密钥等敏感信息。
- 涉及线上环境的脚本应通过参数或环境变量传入配置。
- 可能修改数据的脚本，执行前必须备份数据库，并确认目标环境。
