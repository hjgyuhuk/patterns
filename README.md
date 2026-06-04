# patterns

管理 patterns 向量数据库的 CLI 工具，底层使用 DuckDB 存储。

## 用法

```bash
# 1. 插入：遇到问题时，把 situation 和 solution 存入数据库
patterns insert -s "Go map 遍历顺序不确定" -o "用 sorted keys 或 sync.Map"

# 2. 搜索：遇到新问题时，搜索是否有相似 pattern
patterns search -q "go map iteration order"

# 3. 查看：根据搜索结果的 id，获取完整 solution
patterns get -i 3

# 4. 更新：修改已有 pattern
patterns update -i 3 -s "新问题" -o "新方案"

# 5. 废弃：标记 pattern 为废弃（搜索时不再返回）
patterns deprecate -i 3

# 6. 关联：建立 pattern 之间的关联
patterns relate -i 3 -r 5
```

## 安装

### 1. 安装 DuckDB

本系统需要提前安装 [DuckDB](https://duckdb.org/install)。

在 macOS 上可以使用 Homebrew 安装：
```bash
brew install duckdb
```

在其他系统上，请参考 [DuckDB 安装指南](https://duckdb.org/install)。

### 2. 编译本项目

```bash
go build -o patterns .
```

## 环境变量

| 变量 | 必填 | 说明 |
|------|------|------|
| `OPENROUTER_API_KEY` | 是 | OpenRouter API Key |
| `OPENROUTER_EMBEDDINGS_URL` | 否 | Embedding API 地址（默认 `https://openrouter.ai/api/v1/embeddings`） |
| `OPENROUTER_EMBEDDINGS_MODEL` | 否 | Embedding 模型（默认 `openai/text-embedding-3-small`） |

## 命令

### insert - 插入一条 pattern

```bash
patterns insert -s "遇到的问题" -o "解决方案"
```

| 参数 | 缩写 | 必填 | 说明 |
|------|------|------|------|
| `--situation` | `-s` | 是 | 问题描述 |
| `--solution` | `-o` | 是 | 解决方案 |

需要设置 `OPENROUTER_API_KEY` 环境变量，自动生成 embedding。

### search - 按文本相似性搜索

```bash
patterns search -q "how to sort array"
patterns search -q "how to sort array" -l 5
```

| 参数 | 缩写 | 默认值 | 说明 |
|------|------|--------|------|
| `--query` | `-q` | - | 搜索文本（必填） |
| `--limit` | `-l` | 10 | 返回条数 |

需要设置 `OPENROUTER_API_KEY` 环境变量，自动生成 embedding。

输出格式：
```
#1 [similarity=1.0000] id=1 | situation description | updated=2026-06-03 15:30 | related=[5,7]
```

搜索时自动过滤 deprecated=true 的记录。

### get - 根据 id 查看详情

```bash
patterns get -i 7
```

| 参数 | 缩写 | 说明 |
|------|------|------|
| `--id` | `-i` | Pattern ID（必填） |

输出格式：
```
id: 7
situation: 遇到的问题
solution: 解决方案
model: openai/text-embedding-3-small
updated_at: 2026-06-03 15:30:00
deprecated: false
related: [5, 12]
```

### deprecate - 废弃 pattern

```bash
patterns deprecate -i 3
```

| 参数 | 缩写 | 说明 |
|------|------|------|
| `--id` | `-i` | Pattern ID（必填） |

### relate - 关联 pattern

```bash
patterns relate -i 3 -r 5
```

| 参数 | 缩写 | 说明 |
|------|------|------|
| `--id` | `-i` | 源 Pattern ID（必填） |
| `--related` | `-r` | 目标 Pattern ID（必填） |

### update - 更新 pattern

```bash
patterns update -i 3 -s "新问题" -o "新方案"
patterns update -i 3 -o "新方案"
```

| 参数 | 缩写 | 说明 |
|------|------|------|
| `--id` | `-i` | Pattern ID（必填） |
| `--situation` | `-s` | 问题描述 |
| `--solution` | `-o` | 解决方案 |

更新时自动重新生成 embedding，搜索时限定相同 model。

## 数据库

数据存储在 `~/.agents/memory/patterns.db`，表结构：

```sql
CREATE SEQUENCE seq_patterns_id START 1;
CREATE TABLE patterns (
    id INTEGER DEFAULT nextval('seq_patterns_id'),
    situation TEXT,
    solution TEXT,
    model TEXT,
    embedding FLOAT[1536],
    updated_at TIMESTAMP DEFAULT now(),
    deprecated BOOLEAN DEFAULT false,
    related INTEGER[]
);
```
