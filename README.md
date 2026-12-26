# Kyudai LLM Context Bridge

**モデルを切り替えても、文脈をつなぐ。 / Change the model. Carry the context.**

[公開サイト / Website](https://lorendw7.github.io/kyudai-llm-context-bridge/) · [作業計画 / Plan](PLAN.md) · [協働規則 / Collaboration](AGENTS.md) · [MIT](LICENSE)

九州大学RAプロジェクトに由来する独立した研究リポジトリです。LLM切替時の文脈継続、記憶の正確さ、処理負担を調べます。大学公式サイト・公認サービスではありません。共有対象は推論資源であり、会話・記憶・権限は利用者ごとに分離します。

This independent repository originates in a Kyushu University RA project. It studies context continuity, memory correctness and processing overhead when switching LLMs. It is not an official university website or endorsed service. Inference capacity may be shared; conversations, memories and permissions stay separate per user.

## 何を作るか / What we are building

研究者がAに「締切は12日」と伝え、同じ会話でBに「15日に訂正」と伝えてから、再びAに締切を尋ねます。bridgeはAに渡した文脈と実際の回答を記録します。15日を答えられたかは評価の対象で、12日と答えた場合も結果に残します。

A researcher tells model A the deadline is the 12th, corrects it to the 15th with model B in the same conversation, then asks A for the deadline. The bridge records which context was given to A and what A actually answered. Whether A answers the 15th is what gets evaluated, and an answer of the 12th stays in the results.

![同じsessionと出典を保ちながらモデルAからB、Aへ切り替える設計案 / Proposed model A to B to A handoff preserving the same session and sources](website/assets/context-continuity.svg)

説明用の合成図で、実測ではありません。 / A synthetic design illustration, not a measurement.

選択済みのA案はGo + Ollama + Mem0 OSSです。Goが会話・権限・切替を管理し、Python workerが記憶を、Ollamaがlocal推論を担います。人と他のprogramはまずCLIと `/v1` のAPIを使い、React研究UIはその検証の後に加えます。依存は `HTTP → app → domain` の向きだけで、adapterはapp側の小さなinterfaceを実装します。packageは実際の境界が必要になった時に抽出します。

Selected Route A uses Go + Ollama + Mem0 OSS. Go manages conversations, authorization and switching, a Python worker handles memory, and Ollama provides local inference. People and other programs first use the CLI and the `/v1` API, and the React research UI is added after that is verified. Dependencies point only `HTTP → app → domain`, and adapters implement small app-owned interfaces. Packages are extracted when a concrete boundary requires them.

## 現在の状態 / Status

2026-12-22に原型が完成しました。`/v1` のAPIと最小CLIで、一つの会話を実modelの間でA → B → Aと切り替えられます。玄界でQwen3.8 27BとGemma 4 31Bを使って一回確かめ、各modelはそれまでの会話をすべて読み、最後の回答は訂正後の日付でした。一回の観測で、評価ではありません。認証、session、turnの状態・再送・取消・期限、履歴の組み立て、Ollama adapterのtestが通っています。会話はmemoryだけにあり、再起動で消えます。

The prototype was completed on 2026-12-22. Through the `/v1` API and the minimal CLI, one conversation can switch between real models as A → B → A. It was checked once on Genkai with Qwen3.8 27B and Gemma 4 31B: each model read the whole conversation so far, and the last reply gave the corrected date. This is one observation, not an evaluation. Tests pass for authentication, sessions, turn states, resending, cancellation and deadlines, history assembly and the Ollama adapter. Conversations live only in memory and are lost on restart.

その後、modelに入り切らない会話は黙って切らず、理由を付けてturnを失敗にするようにしました（S2-4）。PCの `qwen3:8b`（context 512）での一回の観測で、Ollamaが既定の動作で931 tokenの会話の古い部分をerrorなしに落とし、訂正後の締切を聞かれたmodelが「Unknown.」と答えたためです。この動作は玄界のmodelではまだ確認していません。token数は玄界で測りました（S2-2）。`Hello.` の一通はQwen3.8で14 token、Gemma 4で15 tokenとなり、大半はchat templateの標識です。記憶workerは契約（S3-1）、意味による検索（S3-2）、Mem0 OSS（S3-3）まで動きますが、serverにはまだ接続していません。最初の観測では、訂正の後もMem0は両方の事実を残し、古い方を先に返しました。いまは文脈の渡し方の3方式（完全履歴、直近N turn、逐次要約）に着手しています（S3-4a）。直近N turnだけを残す処理はtestに通りましたが、serverではまだ使っておらず、逐次要約と3方式の切替えが残っています。詳細は[完了記録](PLAN.md#done)、次の項目は[作業計画](PLAN.md#sprint)にあります。

Since then, a conversation that does not fit the model is no longer cut silently: the turn fails with a stated reason (S2-4). This follows one observation with `qwen3:8b` on a PC at a context of 512, where Ollama by default dropped the older part of a 931-token conversation without an error and the model answered "Unknown." about the corrected deadline. The new behavior has not been checked with the Genkai models yet. Token counts were measured on Genkai (S2-2): one `Hello.` message is 14 tokens with Qwen3.8 and 15 with Gemma 4, most of them the chat template's markers. The memory worker works up to its contract (S3-1), search by meaning (S3-2) and Mem0 OSS (S3-3), but is not yet connected to the server. In the first observation, Mem0 kept both facts after a correction and returned the old one first. Work has now started on three ways to pass on the context (S3-4a): the full history, the last N turns and a rolling summary. Keeping only the last N turns passes its tests but is not used by the server yet; the rolling summary and the choice among the three remain. Details are in the [done log](PLAN.md#done) and the next items in the [plan](PLAN.md#sprint).

## 進め方 / How we work

1週間のSprintで進めます。[PLAN.md](PLAN.md)が唯一の作業一覧で、backlog、決定記録、完了記録を持ちます。2026-12-12から、利用者は研究の核心9項目を自分で書き、それ以外のcode、test、fixture、文書、公開websiteはassistantが書いて利用者が審読します。詳しくは[協働規則](AGENTS.md)。

Work runs in one-week sprints. [PLAN.md](PLAN.md) is the sole action list and holds the backlog, decision log and done log. Since 2026-12-12 the user personally writes the nine research-core items; the assistant writes all other code, tests, fixtures, documents and the public website, and the user reviews them. See the [collaboration guidelines](AGENTS.md).

## 配置 / Repository map

| 場所 / Location | 内容 / Content |
| --- | --- |
| `cmd/bridge/` | Go実装と隣接test / Go implementation and adjacent tests |
| `cmd/bridgectl/` | 最小CLI（S4-0）。HTTPだけでserverを使う / The minimal CLI (S4-0), which uses the server over HTTP only |
| `cmd/bridgerun/` | 実行のmanifestを書き、照合する（S5-1の草案、項目は未決定） / Writes and checks the manifest of a run (S5-1 draft; its fields are not decided) |
| `internal/` | `manifest`：`bridgerun` の処理。`ollama`：Ollama adapter（S2-3）。`cli`：最小CLIの処理。`memory`：記憶workerのclient（S3-1、server未接続） / `manifest`: the logic of `bridgerun`; `ollama`: the Ollama adapter (S2-3); `cli`: the minimal CLI's logic; `memory`: the memory worker's client (S3-1, not yet wired into the server) |
| `worker/` | Pythonの記憶workerとtest。embedderによる意味の検索（S3-2）とMem0（S3-3）。記憶はprocess内だけ / The Python memory worker and its tests, with search by meaning through an embedder (S3-2) and Mem0 (S3-3); memories live only in the process |
| `contracts/` | GoとPythonのtestが両方読む契約の例 / Contract examples read by both the Go and Python tests |
| `tests/` | 合成設定での起動testと、偽のOllamaによる玄界scriptのtest / Startup test with synthetic configuration, and tests of the Genkai scripts against a fake Ollama |
| `scripts/` | link・website構造・秘密のpatternの検査。`genkai/`：玄界で実行する取得・試走・測定のscript / Checks for links, website structure and common secret patterns. `genkai/`: download, smoke and measurement scripts to run on Genkai |
| `website/` | 日英の公開説明site。固定の合成例だけ / Public JA/EN site with fixed synthetic examples only |
| `web/` | 未作成。検証後のReact研究UI / Not yet created: the React research UI after verification |
| `presentations/` | ignoredのlocal発表資料。stage・upload対象外 / Ignored local presentation material, never staged or uploaded |

## 確認する / Check the code

go.modはGo 1.25.0を宣言し、検証にはWindows Go 1.26.0を使っています。model・memory packageは不要です。記憶workerのtestはPythonの標準libraryだけを使い、Python 3.13で確認しました。起動testは合成設定を子processだけに渡し、127.0.0.1:8080を使います。

go.mod declares Go 1.25.0, and verification uses Windows Go 1.26.0. No model or memory packages are needed. The memory worker's tests use only the Python standard library and were checked with Python 3.13. The startup test passes synthetic configuration only to child processes and uses 127.0.0.1:8080.

```sh
gofmt -l .
go vet ./...
go test -race ./... -count=1
python tests/test_bridge_startup.py
python -m unittest discover -s worker
python tests/test_s3_4a_policies.py
python tests/test_large_smoke.py
python scripts/check_repository.py
node --check website/assets/demo.js
```

手動の `go run ./cmd/bridge` には `BRIDGE_TOKEN`、`BRIDGE_LAB_ID`、`BRIDGE_USER_ID`、`BRIDGE_MODEL_IDS`（空白なしのcomma区切り）が必要です。任意の `BRIDGE_LISTEN_ADDRESS` はloopbackの `host:port` で、既定は `127.0.0.1:8080` です。任意の `BRIDGE_OLLAMA_URL` はloopback IPの `http://host:port` で、既定は `http://127.0.0.1:11434` です。turnの送信は、`BRIDGE_MODEL_IDS` に書いたmodelをそのOllamaで生成します（S2-3）。任意の `BRIDGE_CONTEXT_TOKENS`（512以上の整数、既定8192）は、会話と回答を合わせたtokenの上限です。入り切らない会話は黙って切らず、turnを失敗にして理由 `context_too_long` を返します（S2-4）。healthだけが公開で、`/v1/` は `Authorization: Bearer <token>` を要求します。Ctrl+Cで受付を止め、進行中の要求を待って終了します。

Manual `go run ./cmd/bridge` requires `BRIDGE_TOKEN`, `BRIDGE_LAB_ID`, `BRIDGE_USER_ID` and `BRIDGE_MODEL_IDS` (comma-separated, no whitespace). Optional `BRIDGE_LISTEN_ADDRESS` is a loopback `host:port`, defaulting to `127.0.0.1:8080`. Optional `BRIDGE_OLLAMA_URL` is `http://host:port` on a loopback IP, defaulting to `http://127.0.0.1:11434`; submitted turns are generated by that Ollama with the models listed in `BRIDGE_MODEL_IDS` (S2-3). Optional `BRIDGE_CONTEXT_TOKENS` (a whole number of at least 512, default 8192) is the token limit for the conversation and its answer together. A conversation that does not fit is never cut silently: the turn fails with the reason `context_too_long` (S2-4). Only health is public, and `/v1/` requires `Authorization: Bearer <token>`. Ctrl+C stops accepting, waits for in-flight requests and exits.

最小CLIは `go run ./cmd/bridgectl` で、`session new`、`send --session ID --model MODEL TEXT`（`-` で標準入力）、`show --session ID` だけを持ちます。serverは `BRIDGE_URL`（既定 `http://127.0.0.1:8080`）、tokenは `BRIDGE_TOKEN` だけから読み、引数にはしません。stdoutは結果だけで、request IDとerrorはstderrに出ます。`send` は回答まで待ち、受理後に結果が分からないまま終われば終了code 6です。同じ `--request-id` と本文で再送すると同じturnを返します。終了codeの一覧は `bridgectl help` にあります。

The minimal CLI is `go run ./cmd/bridgectl`, with only `session new`, `send --session ID --model MODEL TEXT` (`-` reads standard input) and `show --session ID`. It reads the server from `BRIDGE_URL` (default `http://127.0.0.1:8080`) and the token only from `BRIDGE_TOKEN`, never from an argument. stdout carries only results; request IDs and errors go to stderr. `send` waits for the answer; if it ends after acceptance without knowing the outcome, the exit code is 6, and resending with the same `--request-id` and text returns the same turn. `bridgectl help` lists the exit codes.

記憶workerは `python worker/memory_worker.py` で起動します。`BRIDGE_WORKER_TOKEN`（16文字以上）が必要です。`BRIDGE_WORKER_EMBEDDING_MODEL=bge-m3` を指定すると、`BRIDGE_WORKER_OLLAMA_ADDRESS`（既定 `127.0.0.1:11434`）のOllamaで意味による検索をします。指定しなければ語の一致で検索します。さらに `BRIDGE_WORKER_MEM0_MODEL=qwen3:8b` を指定すると、Mem0が記憶する内容を決めます。これには [requirements-mem0.txt](worker/requirements-mem0.txt) のpackageと、`OLLAMA_CONTEXT_LENGTH=16384` 以上で起動したOllamaが必要です。待受は `BRIDGE_WORKER_ADDRESS`（既定 `127.0.0.1:8090`）で、どちらもloopbackだけです。

The memory worker starts with `python worker/memory_worker.py` and requires `BRIDGE_WORKER_TOKEN` (at least 16 characters). With `BRIDGE_WORKER_EMBEDDING_MODEL=bge-m3` it searches by meaning through the Ollama at `BRIDGE_WORKER_OLLAMA_ADDRESS` (default `127.0.0.1:11434`); without it, search matches words. With `BRIDGE_WORKER_MEM0_MODEL=qwen3:8b` as well, Mem0 decides what to remember; this needs the packages in [requirements-mem0.txt](worker/requirements-mem0.txt) and an Ollama started with `OLLAMA_CONTEXT_LENGTH=16384` or more. It listens on `BRIDGE_WORKER_ADDRESS` (default `127.0.0.1:8090`). Both addresses must be loopback.

<a id="security"></a>

## 安全と機密情報 / Security and sensitive data

credential、私的会話、個人情報、攻撃可能な詳細をpublic issueに書かないでください。GitHubのprivate vulnerability reportingが有効ならSecurity → Report a vulnerabilityを、無効なら機密を含めずにprivateな連絡方法を求めるissueを使います。応答時間は保証しません。

Do not post credentials, private conversations, personal information or exploitable details in public issues. If GitHub private vulnerability reporting is enabled, use Security → Report a vulnerability; otherwise open an issue asking for a private channel, without sensitive details. No response time is guaranteed.

- testで確かめていない対策を「安全」と表現しません。各対策はbacklogの項目とtestを持ちます。 / A control is not called secure until a test confirms it. Each control has a backlog item and a test.
- tokenをcommandの引数、設定file、logに置きません。後のUIでもbuild変数、localStorage、console logに秘密を置きません。 / Tokens never go in command arguments, config files or logs. The later UI keeps no secrets in build variables, localStorage or console logs.
- loopbackは同じhostの他processを隔離しません。raw model API、worker、DB fileも保護の対象です。 / Loopback does not isolate other processes on the host. Raw model APIs, the worker and DB files also need protection.
- model出力と検索した記憶は信頼できないtextです。export、backup、WAL、test trace、shell履歴も本文を含み得るため、初期の検証は合成dataだけで行います。 / Model output and retrieved memory are untrusted text. Exports, backups, WAL, test traces and shell history can hold content, so early checks use synthetic data only.
- credentialを誤って公開したら発行元で失効させます。最新fileから消してもGit履歴には残ります。 / If a credential is exposed, revoke it with its issuer. Removing it from the latest file does not erase Git history.

## 範囲とライセンス / Scope and license

一般向けSaaS、file RAG、agent tools、商用API、fine-tuningは範囲外です。2026-12-12に目標が複数の研究室または全学で使うserviceになりました。いまは研究段階で、loopback・一つのtoken・合成dataだけで動かし、他の人にはまだ開いていません。依存の導入、大型modelの取得、有料API、遠隔実行は事前の許可が必要です。私的会話、weights、DB、実験のraw出力は公開しません。

A public SaaS, file RAG, agent tools, commercial APIs and fine-tuning are out of scope. On 2026-12-12 the goal became a service used across several labs or the whole university. The project is now in its research phase, running on loopback with one token and synthetic data only, and is not yet open to other people. Installing dependencies, downloading large models, paid APIs and remote execution need prior authorization. Private conversations, weights, databases and raw experiment output are not published.

[LICENSE](LICENSE)は標準MITの英語原文です。著作権表示と許諾文を残す条件で、使用・複製・変更・配布を許可し、無保証で提供します。この説明は原文を置き換えず、第三者のcode・modelの条件を変えません。

[LICENSE](LICENSE) holds the standard MIT text: use, copying, modification and distribution are permitted provided the copyright and permission notice is kept, without warranty. This summary does not replace the license or change third-party code or model terms.
