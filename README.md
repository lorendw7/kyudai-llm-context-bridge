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

2026-12-18現在、L1–L3とL4-1〜L4-8が完了しています。localhostのhealth、Bearer認証、所有sessionの作成・取得・一覧、許可model一覧、turnの8状態と遷移、再送判定、同時要求の原子的な受理、待機上限付きexecutorとmemory上のA → B → A（合成model）、生成期限・取消・遅れた回答の拒否、modelを戻した時に渡す履歴の組み立て、HTTP経由のturnの送信・照会・取消と会話の再読込（testでは合成modelによるA → B → A）です。turnのrouteはまだ起動するserverに接続しておらず、Ollama adapter（S2-3）と一緒に接続します。sessionはmemoryだけで再起動で消え、実modelはまだ呼びません。進行中のSprintと次の項目は[作業計画](PLAN.md#sprint)にあります。

As of 2026-12-18, L1–L3 and L4-1 to L4-8 are done: localhost health, Bearer authentication, creating, reading and listing owned sessions, the model allowlist, the eight turn states and transitions, replay checks, atomic admission of concurrent requests, a bounded executor with in-memory A → B → A over synthetic models, generation deadlines, cancellation and refusal of late answers, assembly of the history a model reads after switching back, and submitting, looking up and cancelling turns and reloading the conversation over HTTP (A → B → A with synthetic models in tests). The turn routes are not yet wired into the running server; they are wired together with the Ollama adapter (S2-3). Sessions live in memory and are lost on restart, and no real model is called yet. The current sprint and next items are in the [plan](PLAN.md#sprint).

## 進め方 / How we work

1週間のSprintで進めます。[PLAN.md](PLAN.md)が唯一の作業一覧で、backlog、決定記録、完了記録を持ちます。2026-12-12から、利用者は研究の核心9項目を自分で書き、それ以外のcode、test、fixture、文書、公開websiteはassistantが書いて利用者が審読します。詳しくは[協働規則](AGENTS.md)。

Work runs in one-week sprints. [PLAN.md](PLAN.md) is the sole action list and holds the backlog, decision log and done log. Since 2026-12-12 the user personally writes the nine research-core items; the assistant writes all other code, tests, fixtures, documents and the public website, and the user reviews them. See the [collaboration guidelines](AGENTS.md).

## 配置 / Repository map

| 場所 / Location | 内容 / Content |
| --- | --- |
| `cmd/bridge/` | Go実装と隣接test / Go implementation and adjacent tests |
| `cmd/bridgectl/` | 最小CLI（S4-0）。HTTPだけでserverを使う / The minimal CLI (S4-0), which uses the server over HTTP only |
| `internal/` | `ollama`：Ollama adapter（S2-3）。`cli`：最小CLIの処理 / `ollama`: the Ollama adapter (S2-3); `cli`: the minimal CLI's logic |
| `tests/` | 合成設定での起動test / Startup test with synthetic configuration |
| `scripts/` | link・website構造・秘密のpatternの検査 / Checks for links, website structure and common secret patterns |
| `website/` | 日英の公開説明site。固定の合成例だけ / Public JA/EN site with fixed synthetic examples only |
| `web/` | 未作成。検証後のReact研究UI / Not yet created: the React research UI after verification |
| `presentations/` | ignoredのlocal発表資料。stage・upload対象外 / Ignored local presentation material, never staged or uploaded |

## 確認する / Check the code

go.modはGo 1.25.0を宣言し、検証にはWindows Go 1.26.0を使っています。model・memory packageは不要です。起動testは合成設定を子processだけに渡し、127.0.0.1:8080を使います。

go.mod declares Go 1.25.0, and verification uses Windows Go 1.26.0. No model or memory packages are needed. The startup test passes synthetic configuration only to child processes and uses 127.0.0.1:8080.

```sh
gofmt -l .
go vet ./...
go test -race ./... -count=1
python tests/test_bridge_startup.py
python scripts/check_repository.py
node --check website/assets/demo.js
```

手動の `go run ./cmd/bridge` には `BRIDGE_TOKEN`、`BRIDGE_LAB_ID`、`BRIDGE_USER_ID`、`BRIDGE_MODEL_IDS`（空白なしのcomma区切り）が必要です。任意の `BRIDGE_LISTEN_ADDRESS` はloopbackの `host:port` で、既定は `127.0.0.1:8080` です。任意の `BRIDGE_OLLAMA_URL` はloopback IPの `http://host:port` で、既定は `http://127.0.0.1:11434` です。turnの送信は、`BRIDGE_MODEL_IDS` に書いたmodelをそのOllamaで生成します（S2-3）。healthだけが公開で、`/v1/` は `Authorization: Bearer <token>` を要求します。Ctrl+Cで受付を止め、進行中の要求を待って終了します。

Manual `go run ./cmd/bridge` requires `BRIDGE_TOKEN`, `BRIDGE_LAB_ID`, `BRIDGE_USER_ID` and `BRIDGE_MODEL_IDS` (comma-separated, no whitespace). Optional `BRIDGE_LISTEN_ADDRESS` is a loopback `host:port`, defaulting to `127.0.0.1:8080`. Optional `BRIDGE_OLLAMA_URL` is `http://host:port` on a loopback IP, defaulting to `http://127.0.0.1:11434`; submitted turns are generated by that Ollama with the models listed in `BRIDGE_MODEL_IDS` (S2-3). Only health is public, and `/v1/` requires `Authorization: Bearer <token>`. Ctrl+C stops accepting, waits for in-flight requests and exits.

最小CLIは `go run ./cmd/bridgectl` で、`session new`、`send --session ID --model MODEL TEXT`（`-` で標準入力）、`show --session ID` だけを持ちます。serverは `BRIDGE_URL`（既定 `http://127.0.0.1:8080`）、tokenは `BRIDGE_TOKEN` だけから読み、引数にはしません。stdoutは結果だけで、request IDとerrorはstderrに出ます。`send` は回答まで待ち、受理後に結果が分からないまま終われば終了code 6です。同じ `--request-id` と本文で再送すると同じturnを返します。終了codeの一覧は `bridgectl help` にあります。

The minimal CLI is `go run ./cmd/bridgectl`, with only `session new`, `send --session ID --model MODEL TEXT` (`-` reads standard input) and `show --session ID`. It reads the server from `BRIDGE_URL` (default `http://127.0.0.1:8080`) and the token only from `BRIDGE_TOKEN`, never from an argument. stdout carries only results; request IDs and errors go to stderr. `send` waits for the answer; if it ends after acceptance without knowing the outcome, the exit code is 6, and resending with the same `--request-id` and text returns the same turn. `bridgectl help` lists the exit codes.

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
