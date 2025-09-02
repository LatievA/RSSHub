# RSSHub

## How to launch the project

Make sure you have docker installed then run:

```bash
docker-compose up --build
```

### How to run cli commands locally

```bash
./run-local.sh fetch
./run-local.sh add --name "bbc" --url "some url"
```
or
```bash
bash run-local.sh fetch
```

### How to run cmd commands in Docker

```bash
docker-compose run --rm rsshub add --name "bbc-world" --url "https://feeds.bbci.co.uk/news/world/rss.xml"
```

## RSSHub CLI Commands

### 1. `rsshub add --name <name> --url <url>`
- Adds new RSS feeds to the database  
- Validates URL format (must start with `http://` or `https://`)  
- Provides clear error messages and usage instructions  

---

### 2. `rsshub fetch`
- Starts the background feed processing with worker pool  
- Handles graceful shutdown with `Ctrl+C`  
- Uses signal handling for proper cleanup  

---

### 3. `rsshub list [--num <number>]`
- Lists available RSS feeds from the database  
- Optional `--num` parameter to limit results  
- Shows all feeds by default  

---

### 4. `rsshub delete --name <name>`
- Removes RSS feeds from the database by name  
- Provides confirmation message  

---

### 5. `rsshub articles --feed-name <name> [--num <number>]`
- Shows latest articles from a specific feed  
- Default shows **3 articles** if `--num` not specified  
- Validates required `--feed-name` parameter  

---

### 6. `rsshub set-interval <duration>`
- Dynamically changes fetch interval while running  
- Accepts time formats like `2m`, `30s`, `1h`  
- Validates minimum interval (**10 seconds**) to prevent DoS  
- Only works when aggregator is running  

---

### 7. `rsshub set-workers <number>`
- Dynamically resizes worker pool while running  
- Validates positive numbers and maximum limit (**50 workers**)  
- Only works when aggregator is running  

---

### 8. `rsshub --help` or `rsshub help`
- Shows comprehensive usage information  
- Lists all commands with examples  
- Matches the format specified in **Task.md**  
