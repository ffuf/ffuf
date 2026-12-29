![ffuf mascot](_img/ffuf_run_logo_600.png)
# ffuf - Fuzz Faster U Fool

用 Go 编写的快速 Web 模糊测试工具。

[English](README.md)

- [安装](https://github.com/ffuf/ffuf#installation)
- [使用示例](https://github.com/ffuf/ffuf#example-usage)
    - [内容发现](https://github.com/ffuf/ffuf#typical-directory-discovery)
    - [虚拟主机发现](https://github.com/ffuf/ffuf#virtual-host-discovery-without-dns-records)
    - [参数模糊测试](https://github.com/ffuf/ffuf#get-parameter-fuzzing)
    - [POST 数据模糊测试](https://github.com/ffuf/ffuf#post-data-fuzzing)
    - [使用外部变异器](https://github.com/ffuf/ffuf#using-external-mutator-to-produce-test-cases)
    - [配置文件](https://github.com/ffuf/ffuf#configuration-files)
- [帮助](https://github.com/ffuf/ffuf#usage)
    - [交互模式](https://github.com/ffuf/ffuf#interactive-mode)


## 安装

- 从 [releases 页面](https://github.com/ffuf/ffuf/releases/latest)[下载](https://github.com/ffuf/ffuf/releases/latest)预编译二进制，解压运行！

  _or_
- Windows 上使用 [Scoop](https://scoop.sh/) 可这样安装：`scoop install ffuf`

  _or_
- Windows 上使用 [Winget](https://learn.microsoft.com/en-us/windows/package-manager/) 可这样安装：`winget install ffuf.ffuf`

  _or_
- macOS 上使用 [homebrew](https://brew.sh) 可这样安装：`brew install ffuf`
  
  _or_
- 如果装了较新的 Go 编译器：`go install github.com/ffuf/ffuf/v2@latest`（更新也用同一命令）
  
  _or_
- `git clone https://github.com/ffuf/ffuf ; cd ffuf ; go get ; go build`

1. ffuf 依赖 Go 1.20 或更高版本。
2. 从源码 checkout 用 go build 构建的版本会显示 `git-<日期>-<commit>` 而非 tag。即使位于某个 tag 上，本地构建也不是官方发布；Go 内嵌的构建信息只给 commit、不给 tag 名，所以我们展示确切的构建 commit。权威的版本化二进制以 releases 页面为准。

## 使用示例

下面的示例只是用 `ffuf` 能完成的最简单任务。

更详细的文档（涵盖许多功能和大量示例）见 ffuf wiki：[https://github.com/ffuf/ffuf/wiki](https://github.com/ffuf/ffuf/wiki)

更全面的文档（含真实使用示例和技巧）推荐 Michael Skelton（[@codingo](https://github.com/codingo)）的优秀指南：
《[Everything you need to know about FFUF](https://codingo.io/tools/ffuf/bounty/2020/09/17/everything-you-need-to-know-about-ffuf.html)》。

你也可以在真实主机上练习 ffuf 扫描（不同课程和用例）：本地用 docker 容器 https://github.com/adamtlangley/ffufme ，或用 Adam Langley [@adamtlangley](https://twitter.com/adamtlangley) 托管的在线版 http://ffuf.me 。

### 典型目录发现

[![asciicast](https://asciinema.org/a/211350.png)](https://asciinema.org/a/211350)

在 URL（`-u`）末尾使用 FUZZ 关键字：

```
ffuf -w /path/to/wordlist -u https://target/FUZZ
```

### 虚拟主机发现（无 DNS 记录）

[![asciicast](https://asciinema.org/a/211360.png)](https://asciinema.org/a/211360)

假设默认虚拟主机的响应大小为 4242 字节，我们可以在 fuzz Host 头时过滤掉该大小的所有响应（`-fs 4242`）：

```
ffuf -w /path/to/vhost/wordlist -u https://target -H "Host: FUZZ" -fs 4242
```

### GET 参数模糊测试

GET 参数名 fuzz 与目录发现非常相似，把 `FUZZ` 关键字放在 URL 的一部分即可。此例同样假设无效参数名的响应大小为 4242 字节。

```
ffuf -w /path/to/paramnames.txt -u https://target/script.php?FUZZ=test_value -fs 4242
```

如果参数名已知，参数值也可以同样 fuzz。此例假设错误的参数值返回 HTTP 状态码 401。

```
ffuf -w /path/to/values.txt -u https://target/script.php?valid_name=FUZZ -fc 401
```

### POST 数据模糊测试

这非常直观，同样使用 `FUZZ` 关键字。此例只 fuzz POST 请求的一部分，并再次过滤掉 401 响应。

```
ffuf -w /path/to/postdata.txt -X POST -d "username=admin\&password=FUZZ" -u https://target/login.php -fc 401
```

### 最大执行时间

如果不想让 ffuf 无限运行，可以用 `-maxtime`。它会在给定时间（秒）后停止__整个__进程。

```
ffuf -w /path/to/wordlist -u https://target/FUZZ -maxtime 60
```

使用递归时，可以用 `-maxtime-job` 控制__每个任务__的最大时间：当前任务在给定时间（秒）后停止，继续下一个。递归发现子目录时会创建新任务。

```
ffuf -w /path/to/wordlist -u https://target/FUZZ -maxtime-job 60 -recursion -recursion-depth 2
```

也可以组合两个参数，同时限制单任务和总执行时间。不使用递归时，两者行为相同。

### 使用外部变异器生成测试用例

此例 fuzz 通过 POST 发送的 JSON 数据，使用 [Radamsa](https://gitlab.com/akihe/radamsa) 作为变异器。

使用 `--input-cmd` 时，ffuf 会以位置序号显示匹配结果；同一序号会以环境变量 `$FFUF_NUM` 传给被调用命令。我们用它作变异器的种子。example1.txt 和 example2.txt 含有效的 JSON payload。我们匹配所有响应，但过滤状态码 `400 - Bad request`：

```
ffuf --input-cmd 'radamsa --seed $FFUF_NUM example1.txt example2.txt' -H "Content-Type: application/json" -X POST -u https://ffuf.io.fi/FUZZ -mc all -fc 400
```

当然，每个 payload 都调用变异器效率不高，也可以预先生成 payload，仍以 [Radamsa](https://gitlab.com/akihe/radamsa) 为例：

```
# Generate 1000 example payloads
radamsa -n 1000 -o %n.txt example1.txt example2.txt

# This results into files 1.txt ... 1000.txt
# Now we can just read the payload data in a loop from file for ffuf

ffuf --input-cmd 'cat $FFUF_NUM.txt' -H "Content-Type: application/json" -X POST -u https://ffuf.io.fi/ -mc all -fc 400
```

### 配置文件

运行 ffuf 时，它会先检查默认配置文件是否存在。`ffufrc` 的默认路径是
`$XDG_CONFIG_HOME/ffuf/ffufrc`。你可以在此文件中配置一个或多个选项，它们会应用于之后每个 ffuf 任务。ffufrc 示例文件在[这里](https://github.com/ffuf/ffuf/blob/master/ffufrc.example)。

配置文件位置的更详细说明见 wiki：
[https://github.com/ffuf/ffuf/wiki/Configuration](https://github.com/ffuf/ffuf/wiki/Configuration)

命令行提供的配置选项会覆盖从默认 `ffufrc` 文件加载的选项。
注意：可多次提供的 CLI 参数不适用此规则，例如 `-H`（header）参数。
这种情况下，命令行的 `-H` 值会_追加_到配置文件的值之后。

另外，如果你想为不同用例使用多个配置文件，可以用 `-config` 命令行参数指定配置文件路径。

<p align="center">
  <img width="250" src="_img/ffuf_juggling_250.png">
</p>

## 用法

要定义 ffuf 的测试用例，在 URL（`-u`）、请求头（`-H`）或 POST 数据（`-d`）的任意位置使用 `FUZZ` 关键字。

```
Fuzz Faster U Fool - v2.1.0

HTTP OPTIONS:
  -H                  Header `"Name: Value"`, separated by colon. Multiple -H flags are accepted.
  -X                  HTTP method to use
  -b                  Cookie data `"NAME1=VALUE1; NAME2=VALUE2"` for copy as curl functionality.
  -cc                 Client cert for authentication. Client key needs to be defined as well for this to work
  -ck                 Client key for authentication. Client certificate needs to be defined as well for this to work
  -d                  POST data
  -http2              Use HTTP2 protocol (default: false)
  -ignore-body        Do not fetch the response content. (default: false)
  -r                  Follow redirects (default: false)
  -raw                Do not encode URI (default: false)
  -recursion          Scan recursively. Only FUZZ keyword is supported, and URL (-u) has to end in it. (default: false)
  -recursion-depth    Maximum recursion depth. (default: 0)
  -recursion-strategy Recursion strategy: "default" for a redirect based, and "greedy" to recurse on all matches (default: default)
  -replay-proxy       Replay matched requests using this proxy.
  -sni                Target TLS SNI, does not support FUZZ keyword
  -timeout            HTTP request timeout in seconds. (default: 10)
  -u                  Target URL
  -x                  Proxy URL (SOCKS5 or HTTP). For example: http://127.0.0.1:8080 or socks5://127.0.0.1:8080

GENERAL OPTIONS:
  -V                  Show version information. (default: false)
  -ac                 Automatically calibrate filtering options (default: false)
  -acc                Custom auto-calibration string. Can be used multiple times. Implies -ac
  -ach                Per host autocalibration (default: false)
  -ack                Autocalibration keyword (default: FUZZ)
  -acs                Custom auto-calibration strategies. Can be used multiple times. Implies -ac
  -c                  Colorize output. (default: false)
  -config             Load configuration from a file
  -json               JSON output, printing newline-delimited JSON records (default: false)
  -maxtime            Maximum running time in seconds for entire process. (default: 0)
  -maxtime-job        Maximum running time in seconds per job. (default: 0)
  -noninteractive     Disable the interactive console functionality (default: false)
  -p                  Seconds of `delay` between requests, or a range of random delay. For example "0.1" or "0.1-2.0"
  -rate               Rate of requests per second (default: 0)
  -s                  Do not print additional information (silent mode) (default: false)
  -sa                 Stop on all error cases. Implies -sf and -se. (default: false)
  -scraperfile        Custom scraper file path
  -scrapers           Active scraper groups (default: all)
  -se                 Stop on spurious errors (default: false)
  -search             Search for a FFUFHASH payload from ffuf history
  -sf                 Stop when > 95% of responses return 403 Forbidden (default: false)
  -t                  Number of concurrent threads. (default: 40)
  -v                  Verbose output, printing full URL and redirect location (if any) with the results. (default: false)

MATCHER OPTIONS:
  -mc                 Match HTTP status codes, or "all" for everything. (default: 200-299,301,302,307,401,403,405,500)
  -ml                 Match amount of lines in response
  -mmode              Matcher set operator. Either of: and, or (default: or)
  -mr                 Match regexp
  -ms                 Match HTTP response size
  -mt                 Match how many milliseconds to the first response byte, either greater or less than. EG: >100 or <100
  -mw                 Match amount of words in response

FILTER OPTIONS:
  -fc                 Filter HTTP status codes from response. Comma separated list of codes and ranges
  -fl                 Filter by amount of lines in response. Comma separated list of line counts and ranges
  -fmode              Filter set operator. Either of: and, or (default: or)
  -fr                 Filter regexp
  -fs                 Filter HTTP response size. Comma separated list of sizes and ranges
  -ft                 Filter by number of milliseconds to the first response byte, either greater or less than. EG: >100 or <100
  -fw                 Filter by amount of words in response. Comma separated list of word counts and ranges

INPUT OPTIONS:
  -D                  DirSearch wordlist compatibility mode. Used in conjunction with -e flag. (default: false)
  -e                  Comma separated list of extensions. Extends FUZZ keyword.
  -enc                Encoders for keywords, eg. 'FUZZ:urlencode b64encode'
  -ic                 Ignore wordlist comments (default: false)
  -input-cmd          Command producing the input. --input-num is required when using this input method. Overrides -w.
  -input-num          Number of inputs to test. Used in conjunction with --input-cmd. (default: 100)
  -input-shell        Shell to be used for running command
  -mode               Multi-wordlist operation mode. Available modes: clusterbomb, pitchfork, sniper (default: clusterbomb)
  -request            File containing the raw http request
  -request-proto      Protocol to use along with raw request (default: https)
  -w                  Wordlist file path and (optional) keyword separated by colon. eg. '/path/to/wordlist:KEYWORD'

OUTPUT OPTIONS:
  -debug-log          Write all of the internal logging to the specified file.
  -o                  Write output to file
  -od                 Directory path to store matched results to.
  -of                 Output file format. Available formats: json, ejson, html, md, csv, ecsv (or, 'all' for all formats) (default: json)
  -or                 Don't create the output file if we don't have results (default: false)

EXAMPLE USAGE:
  Fuzz file paths from wordlist.txt, match all responses but filter out those with content-size 42.
  Colored, verbose output.
    ffuf -w wordlist.txt -u https://example.org/FUZZ -mc all -fs 42 -c -v

  Fuzz Host-header, match HTTP 200 responses.
    ffuf -w hosts.txt -u https://example.org/ -H "Host: FUZZ" -mc 200

  Fuzz POST JSON data. Match all responses not containing text "error".
    ffuf -w entries.txt -u https://example.org/ -X POST -H "Content-Type: application/json" \
      -d '{"name": "FUZZ", "anotherkey": "anothervalue"}' -fr "error"

  Fuzz multiple locations. Match only responses reflecting the value of "VAL" keyword. Colored.
    ffuf -w params.txt:PARAM -w values.txt:VAL -u https://example.org/?PARAM=VAL -mr "VAL" -c

  More information and examples: https://github.com/ffuf/ffuf
```

### 交互模式

ffuf 运行中按 `ENTER`，进程暂停并进入类 shell 的交互模式：
```
entering interactive mode
type "help" for a list of commands, or ENTER to resume.
> help

available commands:
 afc  [value]             - append to status code filter 
 fc   [value]             - (re)configure status code filter 
 afl  [value]             - append to line count filter 
 fl   [value]             - (re)configure line count filter 
 afw  [value]             - append to word count filter 
 fw   [value]             - (re)configure word count filter 
 afs  [value]             - append to size filter 
 fs   [value]             - (re)configure size filter 
 aft  [value]             - append to time filter 
 ft   [value]             - (re)configure time filter 
 rate [value]             - adjust rate of requests per second (active: 0)
 queueshow                - show job queue
 queuedel [number]        - delete a job in the queue
 queueskip                - advance to the next queued job
 restart                  - restart and resume the current ffuf job
 resume                   - resume current ffuf job (or: ENTER) 
 show                     - show results for the current job
 savejson [filename]      - save current matches to a file
 help                     - you are looking at it
> 
```

在此模式下，可以重新配置过滤器、管理队列、把当前状态保存到磁盘。

（重新）配置过滤器时，新过滤器会追溯生效，内存中本应被新过滤器滤掉的误报匹配会被删除。

用 `show` 命令可打印匹配的新状态，效果如同这些匹配刚被 `ffuf` 发现时一样。

由于「阴性」匹配不存入内存，放宽过滤器无法找回已丢失的匹配。
这种情况下可用 `restart` 命令重置状态，从头开始当前任务。

<p align="center">
  <img width="250" src="_img/ffuf_waving_250.png">
</p>

## 参与贡献

欢迎提交 bug 报告、功能请求和 pull request。入门见
[CONTRIBUTING.md](CONTRIBUTING.md)，架构与测试文档见
[wiki 的 Contributing 部分](https://github.com/ffuf/ffuf/wiki/Contributing)。

## 许可证

ffuf 以 MIT 许可证发布。见 [LICENSE](https://github.com/ffuf/ffuf/blob/master/LICENSE)。
