# 今天吃什么？ 🍜

## 启动 Go 服务

在项目根目录运行 `docker compose up --build`，然后打开 http://127.0.0.1:8080 。端口被占用时可用 `PORT=9090 docker compose up --build`。运行 `docker compose down` 停止并移除容器。

也可以用 Go 1.23 或更高版本运行 `go run .`，无需第三方依赖。

`GET /healthz` 返回 `ok`。`POST /api/draw` 接收最多 64 KiB 的 JSON，`previous` 可省略。服务端不保存菜单或历史记录。

```sh
curl -H 'Content-Type: application/json' -d '{"dishes":["面条","水饺"],"previous":"面条"}' http://127.0.0.1:8080/api/draw
```

示例返回 `{"dish":"水饺"}`。空菜单或无效 JSON 返回 400，超限返回 413。

## 离线使用

双击 `index.html`，在浏览器里点击「帮我选一道」，就能从菜单中随机抽一道菜。无需安装依赖，可以离线使用。

展开「编辑菜单」即可修改候选菜品，用中英文逗号或换行分隔。重复的菜名只算一次；有两道及以上不同菜品时，连续两次不会抽到同一道菜。
