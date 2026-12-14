# <img src="https://raw.githubusercontent.com/CloudHolic/hc-mcp/main/assets/icon.svg" alt="" width="40" height="40" align="top"> hc-mcp

<a href="https://serverdex.io/server/io-github-cloudholic-hc-mcp?utm_source=badge"><img src="https://serverdex.io/brand/badge.svg" alt="hc-mcp — listed on Serverdex" width="123" height="40" loading="lazy"></a>

[English](README.md) | 한국어

hc-mcp는 AI 모델이 이 컴퓨터와 다른 머신에서 작업하도록 중계하는 stdio [MCP](https://modelcontextprotocol.io) 서버입니다. [herdr](https://herdr.dev) 데스크톱 앱(herdr-app)의 터미널 데몬인 herdr-core(`hc`)를 거쳐 접근합니다.

모델이 SSH를 직접 열면 무슨 작업을 하는지 사람 눈에 보이지 않습니다. hc-mcp는 그 접근을 `hc`로 중계해 사용자가 다음을 할 수 있게 합니다.

- **보기**: 모델이 시작한 모든 터미널이 herdr-app에서 머신별 hc-mcp space의 탭으로 나타납니다.
- **제한하기**: 모든 머신과 권한은 사용자가 켜기 전까지 꺼져 있습니다.
- **검토하기**: 거부된 호출까지 포함해 모든 호출이 활동 로그에 남습니다.

![hc-mcp space의 감시 mod: 모델이 시작한 터미널과, 거부·실패를 포함한 호출과 그 결과](https://raw.githubusercontent.com/CloudHolic/hc-mcp/main/assets/screenshot.png)

hc-mcp는 협조적인 모델의 작업을 보이게 하고 범위 안에 두는 도구이며, 보안 경계가 아닙니다. [위협 모델](#위협-모델)을 참고하세요.

## 목차

- [실행 전제](#실행-전제)
- [설치](#설치)
- [클라이언트 등록](#클라이언트-등록)
- [시작하기](#시작하기)
- [감시 mod](#감시-mod)
- [도구](#도구)
- [설정](#설정)
- [herdr-app space](#herdr-app-space)
- [활동 로그](#활동-로그)
- [업데이트](#업데이트)
- [Windows WSL 모드](#windows-wsl-모드)
- [위협 모델](#위협-모델)
- [파일 위치](#파일-위치)
- [제거](#제거)
- [라이선스](#라이선스)

## 실행 전제

- 같은 컴퓨터에 herdr-app이 설치되어 있어야 합니다. `~/.config/herdr-app`(또는 `HERDR_APP_HOME`) 디렉터리가 존재해야 하며, 설치 여부만 확인하고 실행 중인지는 따지지 않습니다.
- `hc`가 `PATH`에 있거나 `--hc`로 경로를 지정해야 합니다. [WSL 모드](#windows-wsl-모드)에서는 해당 WSL 배포판 안에 `hc`가 있어야 합니다.
- hc-mcp가 space를 만들려면 `herdr-app`이 `PATH`에 있고 앱 창이 열려 있어야 합니다. 그렇지 않으면 이전에 만들어 둔 space만 사용할 수 있습니다(`allow_without_space` 참고).
- Windows, macOS, Linux를 지원합니다.

## 설치

### 설치 스크립트

macOS, Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/CloudHolic/hc-mcp/main/install.sh | sh
```

Windows(PowerShell):

```powershell
irm https://raw.githubusercontent.com/CloudHolic/hc-mcp/main/install.ps1 | iex
```

특정 릴리스를 설치하려면 `HC_MCP_VERSION`에 태그를 지정하세요.

```sh
curl -fsSL https://raw.githubusercontent.com/CloudHolic/hc-mcp/main/install.sh | HC_MCP_VERSION=v0.1.0 sh
```

```powershell
$env:HC_MCP_VERSION = 'v0.1.0'; irm https://raw.githubusercontent.com/CloudHolic/hc-mcp/main/install.ps1 | iex
```

### Homebrew

```sh
brew install --cask cloudholic/tap/hc-mcp
```

### Scoop

```powershell
scoop bucket add cloudholic https://github.com/CloudHolic/scoop-bucket
scoop install hc-mcp
```

### Chocolatey

```powershell
choco install hc-mcp
```

### npm

Node.js 22 이상이 있으면 미리 설치하지 않아도 클라이언트가 `npx`로 hc-mcp를 실행할 수 있습니다. [클라이언트 등록](#클라이언트-등록)을 참고하세요. 설치해서 쓰려면:

```sh
npm install -g hc-mcp
```

프록시 환경에서는 hc-mcp를 실행하는 클라이언트에 `HTTPS_PROXY`와 함께 `NODE_USE_ENV_PROXY=1`을 설정하세요(Node.js 22.21, 24.5 이상). 그렇지 않으면 Node.js가 프록시 변수를 무시합니다.

hc-mcp는 [MCP Registry](https://registry.modelcontextprotocol.io)에 `io.github.CloudHolic/hc-mcp`로 등록되어 있으며, 이 npm 패키지를 가리킵니다.

### Go

```sh
go install github.com/CloudHolic/hc-mcp/cmd/hc-mcp@latest
```

### 직접 받기

각 [GitHub 릴리스](https://github.com/CloudHolic/hc-mcp/releases)에 시스템별 실행 파일(단독 파일과 압축 파일)과 체크섬 파일이 있습니다.

## 클라이언트 등록

hc-mcp는 stdio로 동작하는 MCP 서버입니다. 실행 파일을 stdio 서버로 등록하세요.

아래 예시는 명령으로 `hc-mcp`를 쓰며, Homebrew, Scoop, Chocolatey, `npm install -g`로 설치해 실행 파일이 `PATH`에 있을 때 동작합니다. 설치 스크립트를 썼다면 전체 경로를 적으세요. 예를 들어 JSON에서는 `/home/me/.config/hc-mcp/hc-mcp` 또는 `C:\\Users\\me\\.config\\hc-mcp\\hc-mcp.exe`처럼 씁니다. 클라이언트는 `~`를 펼치지 않습니다.

Claude Code:

```sh
claude mcp add --scope user hc-mcp -- hc-mcp
```

Claude Desktop(`claude_desktop_config.json`) 또는 같은 형식을 쓰는 클라이언트:

```json
{
  "mcpServers": {
    "hc-mcp": {
      "command": "hc-mcp",
      "args": []
    }
  }
}
```

npx로 실행하려면 명령을 `npx`, 인자를 `-y hc-mcp`로 등록하세요. npx는 hc-mcp를 시작할 때마다 최신 버전을 확인하므로, 클라이언트를 다시 시작하기만 하면 새 릴리스가 적용됩니다.

```sh
claude mcp add --scope user hc-mcp -- npx -y hc-mcp
```

```json
{
  "mcpServers": {
    "hc-mcp": {
      "command": "npx",
      "args": ["-y", "hc-mcp"]
    }
  }
}
```

커맨드라인 옵션:

| 옵션 | 설명 |
|---|---|
| `--config <path>` | 설정 파일 경로. 기본값은 `~/.config/hc-mcp/config.json`입니다. 기본 경로에 파일이 없으면 모든 기본값이 적용되며, 이 옵션으로 지정한 파일이 없으면 오류가 발생합니다. |
| `--hc <path>` | `hc` 실행 파일 경로. 기본값은 `PATH`의 `hc`이며, WSL 모드에서는 herdr-app `settings.json`의 `core`를 따릅니다. |

## 시작하기

처음 설치한 상태에서는 어떤 머신도 허용되어 있지 않으므로 모델에게는 `machines` 도구만 보입니다. `~/.config/hc-mcp/config.json`에서 필요한 머신을 허용하세요. 예를 들어 원격 머신 `my-server`(`hc machine ls`에 나오는 이름)를 허용하려면 다음과 같이 적습니다.

```json
{
  "machines": { "allow": ["my-server"] }
}
```

적지 않은 키는 모두 기본값을 따릅니다. 기본 설정에서 모델은 `my-server`에 자신의 터미널을 시작·읽기·대기·입력·삭제할 수 있고 `deny_paths`에 걸리지 않는 파일을 읽을 수 있습니다. 사용자의 기존 터미널을 건드리거나, `exec`로 보이지 않는 명령을 실행하거나, 파일을 쓰는 것은 기본으로 꺼져 있습니다.

이 컴퓨터에서도 작업하게 하려면 `machines`에 `"local": true`를 더하세요. 이 컴퓨터의 셸은 hc-mcp 설정 파일을 고칠 수 있으므로, [이 컴퓨터 자체의 설정](#머신별-설정)에서 `run`을 끄는 것도 고려하세요([위협 모델](#위협-모델) 참고).

설정을 저장한 뒤 모델에게 `machines`를 호출해 달라고 요청하세요. 도구 목록 변경 알림을 무시하는 클라이언트라면 먼저 클라이언트를 재시작해야 합니다([설정](#설정) 참고).

설정 파일을 직접 편집하는 대신, 아래 감시 mod를 만들어 herdr-app 안에서 바꿀 수도 있습니다.

## 감시 mod

[`MOD_PROMPT.md`](MOD_PROMPT.md)는 코딩 에이전트에게 넘기는 프롬프트입니다. herdr-app이 설치된 컴퓨터에서 이 파일 전체를 에이전트에게 주면 다음 기능을 갖춘 herdr-app mod를 만들어 줍니다.

- 각 머신의 hc-mcp space 첫 탭에 모델이 시작한 터미널과 그 머신의 활동 로그(다른 기기에서 한 호출 포함)를 보여 줍니다.
- 사이드바 런처와 Command Palette 항목(`hc-mcp: Settings & Activity`)을 추가합니다. 둘 다 모든 머신의 활동 로그와 전체 설정을 보는 전역 화면을 엽니다. 런처는 새 `denied`·`error` 항목 수를 확인할 때까지 표시합니다.
- 위험한 설정에 경고를 띄우고, 기본값과 다른 값을 표시해 기본값으로(머신 자체의 값은 전역 값으로) 되돌릴 수 있게 합니다.
- 각 머신이 보관하는 설정을 편집하고, 아직 `config.json`에 남아 있는 머신별 설정을 그 머신으로 옮깁니다.
- `~/.config/hc-mcp/locales/`에 있는 언어로 화면을 보여 줍니다. 영어와 한국어가 hc-mcp에 들어 있으며, 그 폴더에 `<lang>.json`을 추가하면 mod를 다시 만들지 않고도 언어를 늘릴 수 있습니다.
- 활동 로그의 항목 하나, 또는 머신 하나의 기록을 지웁니다.
- 전체 활동 기록 지우기, `config.json` 초기화(mod 자체 설정인 `monitor`와 각 머신이 보관하는 설정은 유지), mod 제거를 설정 맨 끝의 위험 구역(Danger Zone)에 모아 둡니다.
- `~/.config/hc-mcp/`는 남긴 채 herdr-app에서 자신을 제거할 수 있습니다(위험 구역 또는 Command Palette: `hc-mcp: Remove mod`).

프롬프트는 mod가 무엇을 보여 주고 어떻게 동작할지를 정할 뿐 세부 배치까지 정하지는 않으므로, 만들어진 mod는 스크린샷과 모양이 다를 수 있습니다.

hc-mcp는 시작할 때마다 현재 버전에 맞는 프롬프트를 `~/.config/hc-mcp/MOD_PROMPT.md`에 쓰고, 기본 언어 파일도 `~/.config/hc-mcp/locales/`에 동기화합니다(사용자가 직접 추가한 언어 파일은 보존됩니다). 프롬프트를 직접 고치려면 다른 곳에 복사해서 사용하세요. hc-mcp를 업데이트할 때마다, 그리고 herdr-app 업데이트 뒤에 mod가 깨졌을 때 최신 사본을 에이전트에게 다시 주세요. 요청은 처음과 같습니다. 이 프롬프트 하나로 새로 만들 수도, 이전의 어느 버전에서든 갱신할 수도 있습니다.

## 도구

아래 도구 이름은 `tools.prefix`를 뺀 이름입니다. 터미널 주소는 이 컴퓨터에서는 `t7` 또는 이름, 다른 머신에서는 `<machine>/t7` 또는 `<machine>/<name>` 형식입니다. 머신 이름은 `hc machine ls`의 이름을 쓰며, `""`는 이 컴퓨터를 가리킵니다.

| 도구 | 필요한 권한 | 동작 |
|---|---|---|
| `machines` | 항상 노출 | 접근 가능한 머신 목록, 머신별 실제 적용 권한, 터미널 선호(`prefer`), hc-mcp 버전을 반환합니다. |
| `run(machine, purpose, cmd?, cwd?, name?, wait?)` | `own.run` | 해당 머신의 hc-mcp space에 터미널을 시작하고 최대 `run.wait_seconds` 동안 기다립니다. `cmd`를 생략하면 재사용할 셸을 띄웁니다. |
| `ls(machine?)` | `list` | 터미널의 주소, 이름, purpose, 폴더, 상태, 실행 명령을 나열합니다. 남의 터미널은 `others.list`가 켜진 머신에서만 포함됩니다. |
| `get(terminal)`, `read(terminal, lines?)` | `read` | 터미널 하나의 상세 정보 또는 화면·히스토리 출력을 읽습니다. |
| `wait(terminal, timeout?, output?)` | `wait` | 터미널이 끝나거나 특정 텍스트가 출력될 때까지 기다립니다. |
| `send(terminal, text, until?, timeout?)` | `input` (`until` 사용 시 `read` 포함) | 한 줄을 입력합니다. `until`을 주면 명령이 끝날 때 출력하는 표식 줄이 나타날 때까지 기다립니다. |
| `keys(terminal, keys)`, `interrupt(terminal)` | `input` | 키를 입력하거나 실행 중인 프로그램에 인터럽트를 보냅니다. |
| `kill(terminal)`, `rm(terminal)` | `kill` | 터미널을 종료하거나 끝난 터미널을 제거합니다. |
| `exec(machine, cmd, cwd?)` | `exec` | 명령을 실행하고 출력을 돌려줍니다. **herdr-app에 표시되지 않습니다.** |
| `file_read(machine, path, offset?, limit?)` | `file_read` | 텍스트 파일을 읽습니다. |
| `file_write(machine, path, data)` | `file_write` | 파일을 씁니다. |
| `file_edit(machine, path, edits)` | `file_edit` | 파일에서 정확히 일치하는 텍스트를 교체합니다. |
| `panel(machine)` | 접근 가능한 머신 | herdr-app에서 해당 머신의 hc-mcp space와 mod 탭을 엽니다(없으면 생성). |
| `update()` | `update.tool` | hc-mcp 자체를 업데이트합니다. |

`own.*`는 모델이 시작한 터미널에, `others.*`는 그 밖의 모든 터미널에 적용됩니다. 파일 도구는 절대 경로만 받으며 `~`는 펼치지 않습니다.

## 설정

설정 파일은 JSON입니다. hc-mcp는 읽기만 하고, 사용자와 감시 mod가 씁니다. 모든 키와 기본값은 다음과 같습니다.

```json
{
  "owner": "hc-mcp",
  "name_prefix": "mcp-",
  "space_name": "hc-mcp",
  "allow_without_space": false,
  "time_zone": "Local",
  "device_name": "",
  "tools": { "expose": "allowed", "prefix": "" },
  "config": { "on_invalid": "deny_all" },
  "run": { "wait_seconds": 170, "tail_lines": 50, "prefer": "new", "keep_finished": 20, "on_name_conflict": "suffix" },
  "wait": { "default_seconds": 170 },
  "read": { "default_lines": 200 },
  "file_read": { "default_lines": 2000 },
  "log": { "enabled": true, "doc": "hc-mcp-log", "size": 500, "summary_chars": 200, "on_failure": "warn" },
  "update": { "check": true, "tool": false },
  "machines": { "all_remote": false, "allow": [], "local": false },
  "defaults": {
    "permissions": {
      "own": { "run": true, "read": true, "wait": true, "list": true, "input": true, "kill": true },
      "others": { "read": false, "wait": false, "list": false, "input": false, "kill": false },
      "exec": false, "file_read": true, "file_write": false, "file_edit": false
    },
    "deny_paths": [".env*", "**/.ssh/**", "*.pem", "*.key"],
    "cwd_roots": [],
    "cwd_roots_empty": "allow",
    "exec_timeout_seconds": 60
  },
  "per_machine": {},
  "local_machine": {},
  "monitor": null
}
```

| 키 | 설명 |
|---|---|
| `owner` | hc-mcp가 시작하는 터미널에 붙는 `owner` 라벨 값입니다. 이 라벨이 붙은 터미널을 모델의 터미널(own)로 봅니다. |
| `name_prefix` | 그 터미널 이름의 접두사입니다. |
| `space_name` | hc-mcp가 머신마다 만드는 space 이름입니다. 변경 이후 새로 만드는 space부터 적용됩니다. |
| `allow_without_space` | 해당 머신의 space가 없고 지금 만들 수도 없을 때 `run`을 허용할지 정합니다. 이렇게 시작한 터미널은 herdr-app에 보이지 않습니다. |
| `time_zone` | hc-mcp가 기록하는 모든 시각의 시간대입니다. `"Local"`, `"UTC"`, 또는 `"Asia/Seoul"` 같은 IANA 이름을 씁니다. |
| `device_name` | 활동 로그에 남길 이 기기의 이름입니다. 여러 기기에서 쓰는 머신의 로그에서 각 호출이 어디서 왔는지 알 수 있습니다. 64자까지이며, 비워 두면 출발지를 기록하지 않습니다. |
| `tools.expose` | `"allowed"`는 접근 가능한 머신 중 하나라도 허용하는 도구만 노출하고, `"all"`은 모든 도구를 노출하되 호출 시 거부합니다. |
| `tools.prefix` | 서버별로 도구를 묶어 주지 않는 클라이언트를 위한 도구 이름 접두사입니다. |
| `config.on_invalid` | 실행 중 설정 파일이 잘못되었을 때의 동작입니다. `"deny_all"`은 모든 호출을 거부하고, `"keep_last"`는 마지막 정상 설정을 유지합니다. |
| `run` | `wait_seconds`: `run` 대기 시간. `tail_lines`: 반환할 끝 출력 줄 수. `prefer`: 명령마다 새 터미널(`"new"`)과 셸 재사용(`"reuse"`) 중 모델에 안내할 선호. `keep_finished`: 머신당 보관할 종료된 내 터미널 수(0이면 모두 보관). `on_name_conflict`: 이름 충돌 시 번호 붙이기(`"suffix"`) 또는 거부(`"error"`). |
| `wait`, `read`, `file_read` | 각 도구의 기본 한도입니다. |
| `log` | 활동 로그 설정입니다([활동 로그](#활동-로그) 참고). |
| `update` | `check`: 하루 한 번 새 릴리스 확인. `tool`: 모델이 hc-mcp를 직접 업데이트하도록 허용. |
| `machines` | 접근을 허용할 머신입니다. `local`은 이 컴퓨터입니다. 원격 머신은 `all_remote`가 true이거나 `allow`에 이름이 있을 때 접근할 수 있습니다. |
| `defaults` | 접근 가능한 모든 머신의 기본 권한과 제한입니다. 머신에 [자체 설정](#머신별-설정)이 있으면 그 값이 우선합니다. `cwd_roots`는 `run`과 `exec`의 시작 디렉터리를 제한하며, 비어 있을 때는 `cwd_roots_empty`가 `"allow"`이면 어디서나 허용, `"deny"`이면 거부합니다. |
| `per_machine.<name>`, `local_machine` | hc-mcp 0.1.0이 특정 원격 머신이나 이 컴퓨터의 설정을 두던 곳입니다. 여기에 있는 값은 지금도 적용되며, [머신이 보관하는 설정](#머신별-설정)보다 우선합니다. |
| `monitor` | 감시 mod 전용 영역입니다. hc-mcp는 이 안의 값을 해석하지 않습니다. |

### 머신별 설정

한 머신에서 `defaults`와 다르게 할 값은 그 머신에 보관합니다(그 머신 herdr-core의 `hc-mcp-settings` 문서). hc-mcp로 그 머신에 접근하는 모든 기기가 이 설정을 따르며, 이 컴퓨터의 설정도 같은 방식으로 이 컴퓨터에 보관합니다. 감시 mod에서 바꾸거나 다음 명령을 씁니다.

```sh
hc-mcp settings --machine=my-server  # {"version":0,"settings":null}. --machine= 은 이 컴퓨터
hc-mcp settings --machine=my-server --set='{"permissions":{"exec":true}}' --version=0
hc-mcp settings --machine=my-server --set=null --version=1  # 다시 defaults를 따름
```

`--set`은 그 머신의 설정 전체를 바꾸므로 유지할 값도 함께 적어야 합니다. `--version`에는 마지막으로 읽은 버전을 적습니다. 그 사이 누군가 설정을 바꿨다면 아무것도 쓰지 않습니다. Windows PowerShell 5.1과 `cmd.exe`에서는 JSON 안의 `"`를 `\"`로 적어야 합니다.

`permissions`, `deny_paths`, `cwd_roots`, `cwd_roots_empty`, `exec_timeout_seconds`를 `defaults`와 같은 모양으로 지정할 수 있습니다. 여기에 적는 것만으로 머신이 허용되지는 않습니다. 어떤 머신에 접근할지는 각 기기의 `config.json`이 정합니다.

- 각 권한 스위치는 개별적으로 결정됩니다. 머신이 정한 스위치가 우선하고, 생략한 스위치는 `defaults`를 따릅니다. `defaults`는 기기마다 따로이므로, 머신이 정하지 않은 값은 기기에 따라 다를 수 있습니다. 머신이 정한 스위치는 `defaults`와 값이 같았더라도 `defaults`를 바꿀 때 함께 바뀌지 않습니다.
- 목록 항목(`deny_paths`, `cwd_roots`)은 머신이 정하면 전역 목록을 통째로 대체합니다. 특정 머신에 `"deny_paths": []`를 쓰면 그 머신의 모든 보호 패턴이 제거됩니다.

`deny_paths` 패턴은 `/`로 구분된 요소 단위로 비교합니다. `*`, `?`, `[...]`는 한 요소 안에서, `**`는 0개 이상의 요소에 매치되며, `/`로 시작하지 않는 패턴은 모든 깊이에서 매치됩니다. 모든 머신에서 대소문자를 구분하지 않고, Windows가 파일을 열 때 무시하는 끝의 점과 공백, `::$DATA`도 무시하고 비교합니다. 전체 검증 규칙은 [`MOD_PROMPT.md`](MOD_PROMPT.md)의 계약 절을 참고하세요. hc-mcp가 모르는 키가 들어 있으면 그 파일이나 그 머신의 설정 전체가 무효로 처리됩니다.

### 변경 반영 시점

hc-mcp는 매 요청 전에 설정 파일을 확인하므로 저장한 변경은 재시작 없이 다음 호출부터 반영됩니다. 다만 다음 예외가 있습니다.

- `tools.prefix`는 hc-mcp를 재시작해야 반영됩니다.
- 권한을 **끄는** 변경은 호출 시점에 검사하므로 모든 클라이언트에서 즉시 적용됩니다.
- 권한을 **켜는** 변경은 도구를 추가하고 `notifications/tools/list_changed`를 보냅니다. 이 알림을 무시하는 클라이언트는 hc-mcp를 재시작해야 새 도구를 볼 수 있습니다.
- 시작할 때 설정 파일이 잘못되어 있으면 hc-mcp는 오류를 내고 종료합니다.

머신이 보관하는 설정은 읽은 지 30초가 지나면 다시 읽습니다.

- 이 컴퓨터에서 바꾼 것은 다음 호출부터 적용됩니다. 다른 기기에서 바꾼 것은 권한을 끈 경우에도 최대 30초 늦게 적용될 수 있습니다.
- 머신의 설정을 읽지 못하거나 설정이 잘못되어 있으면 `defaults`로 대신하지 않고 그 설정이 필요한 호출을 거부합니다. 이유는 `machines`에 나옵니다.
- `config.json`의 `per_machine`이나 `local_machine`에 어떤 머신의 값이 남아 있으면 그 값만 적용되고 머신이 보관하는 설정은 무시됩니다. `machines`는 그런 머신에 `settings_in_config`를 표시합니다. 감시 mod에서 머신으로 옮길 수 있습니다.
- hc-mcp 0.1.0은 머신이 보관하는 설정을 무시하고 자기 `config.json`만 따르므로, 모든 기기의 hc-mcp를 업데이트하세요.

## herdr-app space

hc-mcp는 herdr-app에 머신마다 `space_name` 이름의 space를 하나씩 유지합니다. 첫 탭에는 감시 mod가 들어가고, 모델이 시작한 터미널은 그 뒤 탭으로 붙습니다. 해당 머신에서 처음 `run`을 호출하거나 모델이 `panel`을 호출할 때 space를 만들며, 사용자가 닫으면 다음에 다시 만듭니다.

어느 space가 hc-mcp space인지는 그 머신에 기록합니다(그 머신 herdr-core의 `hc-mcp-space` 문서). 그래서 hc-mcp로 그 머신에 접근하는 모든 기기가 같은 space를 사용합니다. space 이름은 바꿔도 됩니다. hc-mcp 0.2.0 이하는 이 기록을 기기마다 따로 두어 space를 하나 더 만들 수 있으므로, 모든 기기의 hc-mcp를 업데이트하세요. 이미 두 개가 있다면 모델에게 hc-mcp 패널을 열어 달라고 요청하세요. 사용 중인 space가 열리므로 다른 하나를 닫으면 됩니다.

space를 새로 만들려면 `herdr-app`이 `PATH`에 있고 앱 창이 열려 있어야 합니다. space를 구하지 못하면 `allow_without_space`가 켜져 있지 않는 한 `run`이 거부됩니다.

## 활동 로그

거부된 호출과 hc-mcp가 자동 정리한 종료 터미널을 포함해 모든 도구 호출이 기록됩니다. 항목은 호출 대상 머신의 herdr-core에 있는 doc(`log.doc`)에 저장되므로, hc-mcp로 그 머신에 접속하는 모든 기기에서 같은 로그가 보입니다. 다음 항목은 이 컴퓨터의 herdr-core에 남습니다.

- 이 컴퓨터에 대한 호출과 특정 머신 대상이 아닌 호출
- 설정이 허용하지 않은 머신에 대한 호출(hc-mcp는 그 머신에 접속하지 않습니다)
- 대상 머신에 쓰지 못한 항목

```json
{"id":"…","ts":"2026-11-19T14:03:22.418+09:00","from":"laptop","tool":"run","machine":"my-server","target":"my-server/t7","args_summary":"{\"cmd\":\"make test\",\"purpose\":\"run the tests\"}","result":"ok"}
```

`from`은 호출한 기기의 `device_name`이며, 비어 있으면 생략됩니다. `result`는 `ok`, `denied`(설정으로 거부), `error`(그 밖의 실패), `pending` 중 하나입니다. `machine`은 이 컴퓨터가 `""`, 특정 머신 대상이 아닌 호출은 `null`입니다.

`log.on_failure`가 `"deny"`이면 호출 전에 그 머신에 `pending` 항목을 먼저 쓰고, 쓰지 못하면 호출을 거부하며, 호출이 끝나면 그 항목을 결과로 바꿉니다. `"warn"`이면 그 머신에 기록하지 못해도 경고와 함께 호출을 실행합니다.

```sh
hc-mcp logs                                      # 이 컴퓨터와 허용된 모든 머신의 최근 항목 200개를 JSON으로 출력
hc-mcp logs --machine=my-server --limit=50       # 머신 하나만. --machine= 은 이 컴퓨터
hc-mcp clear-logs --id=<id> --machine=my-server  # 항목 하나 지우기
hc-mcp clear-logs --machine=my-server            # 머신 하나의 기록 지우기
hc-mcp clear-logs --all                          # hc-mcp logs로 볼 수 있는 전부 지우기
hc-mcp clear-logs                                # 이 컴퓨터의 herdr-core에 있는 기록만 지우기
```

감시 mod도 이 명령을 씁니다. herdr-app과 `PATH`에 있는 `hc`가 필요합니다. 머신의 기록을 지우면 모든 기기에서 사라집니다. 접속할 수 없는 머신이 있어도 나머지는 처리합니다. `logs`는 그 머신을 `errors`에 적고, `clear-logs`는 나머지를 지운 뒤 종료 코드 1로 끝납니다. 마지막 두 형태는 hc-mcp 0.1.0이 `~/.config/hc-mcp/logs/`에 남긴 로그 파일도 지웁니다.

한계:

- doc마다 최근 `log.size`개 항목을 유지하며, 1 MiB를 넘게 되면 더 적게 남습니다.
- 머신의 로그를 함께 보려면 모든 기기의 hc-mcp가 0.2.0 이상이고 `log.doc`이 같아야 합니다. `log.size`가 서로 다르면 가장 작은 값만큼만 남습니다.
- 그 머신의 herdr-core를 쓸 수 있는 사람은 로그를 읽고 바꿀 수 있고, `from`은 호출한 기기가 스스로 적는 값입니다. 로그는 확인용 기록이지 증거가 아닙니다.
- hc-mcp 0.1.0의 `log.files` 설정은 계속 받아들이지만 효과가 없습니다.

## 업데이트

```sh
hc-mcp update          # 실행 파일을 최신 릴리스로 교체
hc-mcp update --check  # 새 릴리스가 있는지만 확인
```

`hc-mcp update`는 herdr-app이나 `hc` 없이도 동작합니다. 패키지 관리자나 `go install`로 설치된 경우에는 스스로 교체하지 않고 해당 관리자의 업데이트 명령을 안내하며, npx로 실행 중이면 클라이언트를 다시 시작하기만 하면 됩니다. 교체된 실행 파일은 클라이언트가 hc-mcp를 재시작하면 적용됩니다.

`update.check`가 켜져 있으면 하루에 한 번 GitHub에서 최신 릴리스를 확인하고, 새 버전이 있을 때 `machines` 응답에 버전과 업데이트 방법을 실어 모델이 사용자에게 알릴 수 있게 합니다. 외부 요청을 원치 않으면 `update.check`를 끄세요. `update.tool`을 켜면 모델이 `update` 도구나 셸로 직접 hc-mcp를 업데이트할 수 있습니다.

## Windows WSL 모드

Windows의 herdr-app이 WSL 모드(herdr-app `settings.json`에 `"wsl": "<distro>"`)로 동작할 때는 로컬 herdr-core가 해당 WSL 배포판 안에서 실행되고, herdr-app 창은 Windows에 남습니다. hc-mcp도 같은 방식을 따릅니다.

- hc-mcp는 Windows 실행 파일 그대로 유지되며, 설정과 파일도 `%USERPROFILE%\.config\hc-mcp\`에 남습니다.
- 시작 시 herdr-app의 `settings.json`을 읽어 `wsl.exe`를 통해 배포판 안의 `hc`를 실행합니다. `hc`는 `--hc`, `settings.json`의 `core`, 배포판의 `PATH`, `~/.local/bin` 등 일반적인 설치 경로 순으로 찾습니다.
- 이 컴퓨터의 경로는 `/home/me/project`, `/mnt/c/Users/me` 같은 Linux 경로를 씁니다.
- herdr-app의 WSL 모드를 켜거나 끈 뒤에는 hc-mcp가 새 설정을 읽도록 클라이언트를 재시작하세요.
- Windows와 WSL 배포판의 herdr-core는 서로 다르므로, 이 컴퓨터 자체의 설정과 활동 로그도 모드마다 따로입니다. 한 모드에서 이 컴퓨터에 꺼 둔 권한이 다른 모드에서는 꺼져 있지 않습니다.

## 위협 모델

hc-mcp는 **협조적인 모델을 위한 가드레일이자 가시성 도구이며, 보안 경계가 아닙니다.** 작정하고 우회하려는 모델은 우회할 수 있습니다.

설정과 무관하게 hc-mcp가 항상 보장하는 것:

- 파일 도구(`file_*`)는 hc-mcp의 설정 디렉터리(`~/.config/hc-mcp/`), `--config`로 지정한 파일, 실행 중인 hc-mcp 실행 파일을 항상 거부합니다. 경로 문자열뿐 아니라 파일 식별자(inode/file ID)까지 비교하므로 8.3 단축 이름, 대소문자 변경, 심볼릭 링크·하드 링크도 차단합니다.
- 모든 머신에서 파일 도구는 herdr-core가 활동 로그와 머신 자체의 설정 등을 저장하는 `docs.json`을 거부합니다. Windows 단축 이름처럼 보이는 요소(`SSH~1`)가 든 경로도 원래 이름을 `deny_paths`로 확인할 수 없으므로 거부합니다. 실제 이름이 그런 파일도 마찬가지입니다.
- 명령은 항상 대상 머신의 셸 줄(`line`)로 실행되며, herdr-core template 경로는 쓰지 않습니다.
- hc-mcp가 시작한 터미널은 클라이언트가 실행 중인 터미널의 자식이 되지 않으며, 거기로 알림을 보내지 않습니다.
- 모델은 터미널 라벨을 직접 지정할 수 없습니다.
- herdr-app이 설치되어 있지 않거나, `hc` 프로토콜 세대가 맞지 않거나, 시작 시 `config.json`이 잘못되어 있으면 hc-mcp는 시작하지 않고 종료합니다.

막지 못하는 것:

- **라벨 위조.** "내 터미널(own)"은 `owner` 라벨이 설정의 `owner` 값과 같은 터미널을 뜻합니다. `hc`를 실행할 수 있는 주체라면 누구나 그 라벨을 붙일 수 있습니다.
- **셸 우회.** `run`이나 `exec`가 허용된 머신에서는 모델이 해당 사용자의 권한으로 셸을 쓸 수 있습니다. 셸 안에서 `hc`로 다른 터미널·머신에 접근하거나, 라벨을 바꾸거나, `cd`로 `cwd_roots` 밖으로 나갈 수 있습니다.
- **설정 수정.** 이 컴퓨터(로컬 머신)에서 `run`이나 `exec`가 허용되면 셸로 `config.json`을 고칠 수 있으므로 설정이 스스로를 보호하지 못합니다.
- **머신 자체의 설정 수정.** `run`이나 `exec`가 허용된 머신에서는 셸로 그 머신이 보관하는 설정을 바꿀 수 있습니다. 바뀐 설정은 모든 기기에 적용되지만 그 머신에만 해당하며, 다른 머신을 접근 가능하게 만들지는 못합니다.
- **외부 도구.** 클라이언트 자체의 셸 도구나 직접 SSH 접속은 hc-mcp 바깥에 있습니다.
- **`deny_paths`를 돌아가는 다른 경로.** 링크는 따라가지 않습니다. `C:/secret/**`처럼 드라이브를 적은 패턴은 같은 폴더를 네트워크 공유(`\\host\C$\secret`)로 여는 것을 막지 못합니다.
- **런처/래퍼.** 실제 실행 파일만 보호되며, Scoop shim이나 npm 실행 스크립트처럼 실행 파일을 감싸서 띄우는 래퍼는 보호 대상이 아닙니다.

hc-mcp는 MCP `instructions`와 도구 설명(description)으로도 위 원칙을 모델에게 전달합니다. 이를 모델 프롬프트에 반영하는지는 클라이언트에 따라 다릅니다.

## 파일 위치

활동 로그, 각 머신의 설정, hc-mcp space 기록은 herdr-core에 있습니다. 그 밖에 hc-mcp가 관리하는 파일은 모두 `~/.config/hc-mcp/`(Windows는 `%USERPROFILE%\.config\hc-mcp\`)에 있으며, 시작 시 디렉터리가 없으면 자동으로 만듭니다.

| 파일 | 쓰는 쪽 | 내용 |
|---|---|---|
| `config.json` | 사용자와 감시 mod | 설정(각 머신이 보관하는 설정 제외). |
| `logs/` | hc-mcp 0.1.0 | 그 버전의 로그 파일. 이후 버전은 쓰지 않으며 `hc-mcp clear-logs`가 지웁니다. |
| `spaces.json` | hc-mcp 0.2.0 이하 | 그 버전이 만든 space의 기록. 이후 버전은 쓰지 않으므로 업데이트한 뒤 지워도 됩니다. |
| `locales/` | hc-mcp, 시작할 때마다 | 감시 mod의 번역. 기본 파일은 갱신하고, 사용자가 추가한 파일은 그대로 둡니다. |
| `MOD_PROMPT.md` | hc-mcp, 시작할 때마다 | 감시 mod 프롬프트. |
| `executable` | hc-mcp, 시작할 때마다 | 실행 중인 실행 파일의 경로. 감시 mod가 hc-mcp를 실행할 때 씁니다. |
| `settings-changed` | `hc-mcp settings` | 이 컴퓨터에서 머신의 설정을 마지막으로 바꾼 시각. 실행 중인 서버가 설정을 다시 읽게 합니다. |
| `update.json` | hc-mcp | 마지막으로 릴리스를 확인한 시각과 그 결과. |
| `hc-mcp` (`hc-mcp.exe`) | 설치 스크립트 | 설치 스크립트로 설치한 실행 파일. |

## 제거

1. 감시 mod를 제거합니다(Command Palette: `hc-mcp: Remove mod`).
2. 설치한 방법대로 hc-mcp를 제거합니다. 설치 스크립트를 썼다면 `~/.config/hc-mcp/`의 실행 파일을 지웁니다.
3. `~/.config/hc-mcp/`를 지웁니다. Homebrew에서는 `brew uninstall --zap --cask hc-mcp`가 이 폴더까지 지웁니다.

## 라이선스

[MIT](LICENSE)
