# osc

`oscsend` と同じような形式で OSC メッセージを UDP 送信するコマンドラインアプリケーションです。
Windows と Linux での利用を想定しています。

## ビルド

Go 1.22 以上を用意してください。

```sh
make build
```

Windows/Linux 向けの amd64 バイナリを作る場合:

```sh
make windows
make linux
```

生成物は `build/` に出力されます。

## 使い方

```sh
osc [--timeout 5s] [-q] HOST PORT ADDRESS [TYPES ARGS...]
```

引数:

- `HOST`: 送信先ホスト名または IP アドレス
- `PORT`: 送信先 UDP ポート
- `ADDRESS`: OSC アドレス。例: `/avatar/parameters/Enabled`
- `TYPES`: OSC type tag string。先頭の `,` は省略できます
- `ARGS`: `TYPES` に対応する値

対応 type tag:

- `i`: int32
- `f`: float32
- `s`: string
- `b`: blob。指定した文字列をそのままバイト列として送信
- `T`: true
- `F`: false
- `N`: nil
- `I`: impulse

例:

```sh
osc 127.0.0.1 9000 /chatbox/input s "hello"
osc localhost 9000 /avatar/parameters/Enabled T
osc localhost 9000 /avatar/parameters/Scale f 0.75
osc localhost 9000 /example ifs 12 3.5 text
```

`oscsend` と同様に type tag に先頭カンマを付けても動作します。

```sh
osc localhost 9000 /example ,if 1 2.5
```

## 開発用コマンド

```sh
make test
make clean
```
