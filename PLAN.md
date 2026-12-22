# 作業計画 / Plan

更新 / Updated: 2026-12-22 (Asia/Tokyo)

本書は唯一の作業一覧で、決定記録も兼ねます。進め方、現在のSprint、Product backlog、決定記録、完了記録、評価のゲートをここに置きます。

This file is the sole action list and also the decision log. It holds the way of working, the current sprint, the product backlog, decisions, the done log and the evaluation gates.

2026-12-09に利用者の依頼で文書を整理し、1週間のSprintで進める敏捷開発に切り替えました。`docs/`、`CONTRIBUTING.md`、`SECURITY.md` を削除し、今も有効な決定は[決定記録](#decisions)へ、安全の方針は[README](README.md#security)へ移しました。旧文書と過去の受入記録の全文は削除前のcommit `1b5dc52` に残ります（例：`git show 1b5dc52:docs/contracts.md`）。

On 2026-12-09, at the user's request, the documentation was consolidated and work switched to agile development in one-week sprints. `docs/`, `CONTRIBUTING.md` and `SECURITY.md` were deleted. Decisions still in force moved to the [decision log](#decisions) and the security policy to the [README](README.md#security). The full old documents and acceptance records remain at commit `1b5dc52`, before the deletion (for example `git show 1b5dc52:docs/contracts.md`).

2026-12-12に利用者が目標・設計・分担を見直しました。目標は複数の研究室または全学で使うserviceになり、backlogを[研究段階](#research)と[service段階](#service)に分けました。本人が自分で書くのは研究の核心9項目だけで、残りはassistantが書いて本人が審読します。本人の時間は月30時間です。

On 2026-12-12 the user revised the goal, design and authorship. The goal became a service used across several labs or the whole university, and the backlog was split into a [research phase](#research) and a [service phase](#service). The user personally writes only the nine research-core items; the assistant writes the rest and the user reviews it. The user has 30 hours a month.

<a id="how-we-work"></a>

## 進め方 / How we work

| 要素 / Element | 内容 / Practice |
| --- | --- |
| Sprint | 1週間、水曜から火曜まで。Sprint 3は年末を含め2026-12-18〜12-29、その後は水曜始まりに戻る / One week, Wednesday to Tuesday. Sprint 3 runs 2026-12-18 to 12-29 including the year end, and then the Wednesday start returns |
| 計画 / Planning | Sprintの始めに本人が目標を一つ決め、backlogの上から項目を取る。型とmethodの形を実装前に合意し、assistantがそれに合わせてtestを書く。本人の時間は月30時間（2026-12-12） / At the start the user sets one sprint goal and pulls items from the top of the backlog. Types and method shapes are agreed before implementation, and the assistant writes tests against them. The user has 30 hours a month (2026-12-12) |
| 進行中の上限 / WIP limit | 本人の核心項目は同時に一つ / One core item of the user's in progress at a time |
| 毎回の作業 / Each session | 2026-12-12に利用者が変更。**審読する項目**：①assistantが問いとsignatureを示し、本人がやり方を予測する。②assistantがfileに書いてtestを通す。③2026-12-17に利用者が変更：assistantが具体的な例と比喩を使ってdiffを一行ずつ説明する。④本人が最も大事な一点を自分の言葉で一文に復述し、[完了記録](#done)に残す。**核心の項目**：assistantがtest・signature・hintを示し、本人が先に自分で書く。20分進まなければ次の段のhintを求め、最後の段が参考code。書いた後にassistantがreviewする / Changed by the user on 2026-12-12. **Reviewed items**: (1) the assistant states the question and signatures and the user predicts the approach; (2) the assistant writes the files and makes the tests pass; (3) changed by the user on 2026-12-17: the assistant walks through the diff line by line with a concrete example and an analogy; (4) the user restates the most important point in one sentence in their own words, recorded in the [done log](#done). **Core items**: the assistant gives tests, signatures and hints, and the user writes first. After 20 minutes without progress the user asks for the next level of hint, the last level being reference code. The assistant reviews the result |
| 速度 / Pace | 審読する項目は本人の時間で約1時間、核心の項目は2〜3回の作業を目安とする。過ぎたら範囲を削るか分割する（2026-12-12、assistantの目安） / A reviewed item takes about one hour of the user's time and a core item two or three sessions. Past that, its scope is cut or the item is split (2026-12-12, the assistant's guideline) |
| Review | Sprintの終わりに動く増分をcommandで実演し、[完了記録](#done)に一行で残す / At sprint end, demonstrate the working increment with commands and record it in one line in the [done log](#done) |
| 振り返り / Retrospective | 続ける・変える・試すを各一行、[現在のSprint](#sprint)に書く / One line each for keep, change and try, written in the [current sprint](#sprint) |
| Backlogの整理 / Refinement | assistantが分割と順序を提案し、本人が順序を決める。新しい要求はまずbacklogに入れる / The assistant proposes splits and order, and the user decides the order. New requests enter the backlog first |

担当は[協働規則](AGENTS.md)に従います。本人は研究の核心9項目（L4-7の `buildHistory`、S2-2、S3-4a、S3-2、S3-3、S3-4、S5-4、S6-2、S6-4）を自分で書きます。それ以外のcode、test、fixture、job script、文書、公開websiteはassistantが書き、本人が審読します。設計の決定、依存と取得の許可、遠隔実行は本人が行います。backlogの「成果物と担当」列が各項目の担当で、本人はいつでも変更できます。

Authorship follows the [collaboration guidelines](AGENTS.md). The user personally writes the nine research-core items (`buildHistory` in L4-7, S2-2, S3-4a, S3-2, S3-3, S3-4, S5-4, S6-2 and S6-4). The assistant writes all other code, tests, fixtures, job scripts, documents and the public website, and the user reviews them. Design decisions, approval of dependencies and downloads, and remote execution stay with the user. The "deliverable and author" column names the author of each item, and the user may change it at any time.

<a id="dod"></a>

### 完了の定義 / Definition of done

項目は次をすべて満たした時に完了です。 / An item is done when all of the following hold.

1. 完了条件をtestまたは実演で確かめた。実行していないcheckを成功と書かない。 / Its done-when criteria are confirmed by tests or a demonstration. An unexecuted check is never recorded as passed.
2. `gofmt -l .` が空で、`go vet ./...` と `go test -race ./... -count=1` が成功する。CIでも同じ。 / `gofmt -l .` is empty and `go vet ./...` and `go test -race ./... -count=1` pass, locally and in CI.
3. 核心の項目は本人が自分で書いた。それ以外の項目は本人がassistantの説明でdiffを読み、要点を自分の言葉で一文に復述した。 / The user wrote a core item personally. For any other item the user read the diff through the assistant's walkthrough and restated the key point in one sentence in their own words.
4. 新しい決定を[決定記録](#decisions)に、完了を[完了記録](#done)に日英で書いた。 / New decisions are in the [decision log](#decisions) and the completion in the [done log](#done), in Japanese and English.
5. 合成dataだけを使い、秘密・実会話・model weights・DBをcommitしていない。 / Only synthetic data is used, and no secrets, real conversations, model weights or databases are committed.

各段階は、表の下の「段階の受入」を満たした時に完了です。 / A phase is done when the phase acceptance under its table holds.

<a id="sprint"></a>

## 現在のSprint / Current sprint

**Sprint 3（2026-12-18〜12-29） / Sprint 3 (2026-12-18 to 12-29)**

目標（2026-12-18に本人が確定）：Ollama adapter（S2-3）を `main.go` に接続し、本人のPCの `qwen3:8b` で一回のsmokeを通す。応答の解読は本人が書く。続いて最小CLI（S4-0）。S6-1はSprint 2から持ち越し、smoke jobは玄界で待機中。

Goal (confirmed by the user on 2026-12-18): wire the Ollama adapter (S2-3) into `main.go` and pass one smoke with the `qwen3:8b` on the user's PC. The user writes the response decoding. Then the minimal CLI (S4-0). S6-1 carries over from Sprint 2; its smoke job is queued on Genkai.

| 項目 / Item | 状態 / Status |
| --- | --- |
| S2-3 Ollama adapter | 2026-12-22に完了（[完了記録](#done)） / Done on 2026-12-22 (see the [done log](#done)) |
| S4-0 最小CLI / Minimal CLI | 2026-12-22に完了（[完了記録](#done)） / Done on 2026-12-22 (see the [done log](#done)) |
| S6-1 玄界の環境調査 / Genkai environment survey | 2026-12-18に本人が [login調査](scripts/genkai/s6_1_login_survey.sh) と [smoke job](scripts/genkai/s6_1_smoke.sh) を実行し、12-22に出力を持ち帰った。実測：B群の1 nodeにNVIDIA H100が4枚（各95,830 MiB、driver 620.70.10）、memory 1007 GiB、120 CPU。計算nodeからOllama registry・Hugging Face・GitHubへHTTPSで届く。user権限で127.0.0.1の待受と、homeと `/tmp` からの実行ができる。jobのscriptは3秒で終了。login nodeはRHEL 8.10・glibc 2.28で、`singularity-ce/4.1.3` のmoduleがある。推定：Ollama v0.40.25の[公式Dockerfile](https://github.com/ollama/ollama/blob/v0.40.25/Dockerfile)（2026-12-22参照）はAlmaLinux 8でbuildするため、そのまま動く見込みだが未実行。保存容量：`/home` の上限1024 GBのうち143 GBを使用（12-22）。二つ目のsmoke job（[script](scripts/genkai/s6_1_ollama_smoke.sh) を作成）は12-22に玄界で合格（243秒）：user権限のOllama v0.40.25がloopbackで動き、二つのmodelのdigestが記録と一致し、A → B → Aの順の単発の質問に三回とも「November 15」と答えた。context 8192で両方を載せた時のGPU memoryは40,569 MiB / 95,830 MiB。初回の呼出しはQwen3.8が143秒、Gemma 4が57秒（多くは読込み）、載った後は0.12秒。いずれも一回の観測。残り：jobの消費pointの記録 / On 2026-12-18 the user ran the [login survey](scripts/genkai/s6_1_login_survey.sh) and the [smoke job](scripts/genkai/s6_1_smoke.sh), and brought the output back on 12-22. Measured: one Node Group B node has four NVIDIA H100 GPUs (95,830 MiB each, driver 620.70.10), 1007 GiB of memory and 120 CPUs. The compute node reaches the Ollama registry, Hugging Face and GitHub over HTTPS. With user privileges a process can listen on 127.0.0.1 and run from home and `/tmp`. The job script finished in 3 seconds. The login node has RHEL 8.10 with glibc 2.28 and a `singularity-ce/4.1.3` module. Inferred: the [official Dockerfile](https://github.com/ollama/ollama/blob/v0.40.25/Dockerfile) of Ollama v0.40.25 (accessed 2026-12-22) builds on AlmaLinux 8, so it is expected to run as is, but it has not been run. Storage: 143 GB of the 1024 GB `/home` quota is used (12-22). The [second smoke job](scripts/genkai/s6_1_ollama_smoke.sh) passed on Genkai on 12-22 (243 seconds): Ollama v0.40.25 ran on loopback with user privileges, both model digests matched the record, and separate single questions in the order A → B → A were all answered "November 15". With both models loaded at context 8192, GPU memory was 40,569 of 95,830 MiB. The first call took 143 seconds for Qwen3.8 and 57 for Gemma 4, mostly loading, and 0.12 seconds once loaded. Each is a single observation. Remaining: recording the points a job uses |
| S2-1 modelの選定 / Model selection | 2026-12-22に本人がQwen3.8とGemma 4を選び、version・license・digestを[技術構成](#stack)に記録。保存容量は足りる。assistantが、digestを照合し中断から再開できる [取得script](scripts/genkai/s2_1_fetch.sh) を書き、偽serverで確認した。同日に本人が取得（約40 GB）を許可した。12-22に本人が玄界での取得完了を報告。smoke jobで両modelのdigestの一致を確認し、完了 / On 2026-12-22 the user chose Qwen3.8 and Gemma 4; versions, licenses and digests are in the [technology stack](#stack). The storage quota is sufficient. The assistant wrote a [download script](scripts/genkai/s2_1_fetch.sh) that verifies digests and resumes after interruption, checked against a fake server. The user approved the download (about 40 GB) the same day. On 12-22 the user reported that the download on Genkai finished; the smoke job confirmed both model digests. Done |
| P1 実modelでのA → B → A / A → B → A with real models | 2026-12-22に玄界で合格（[完了記録](#done)） / Passed on Genkai on 2026-12-22 (see the [done log](#done)) |
| S3-1 Goとworkerの契約 / The Go-to-worker contract | 2026-12-22に完了（[完了記録](#done)） / Done on 2026-12-22 (see the [done log](#done)) |

**Sprint 2（2026-12-16〜12-18、本人の希望で早く終了） / Sprint 2 (2026-12-16 to 12-18, closed early at the user's request)**：L4-8完了（[完了記録](#done)）。S6-1はSprint 3へ持ち越し。振り返りはSprint 3の終わりに二つまとめて行う（assistantの提案） / L4-8 done (see the [done log](#done)). S6-1 carries over to Sprint 3. Both retrospectives are held together at the end of Sprint 3 (the assistant's proposal).

**Sprint 1（2026-12-09〜12-15）の振り返り / Sprint 1 retrospective**（assistantの草稿、2026-12-17に本人が審読の変更を決定 / the assistant's draft; the user decided the review change on 2026-12-17）

- 続ける：実装前に形を合意し、testを先に書く。厨師の比喩のように身近な例で説明する。 / Keep: agree on shapes before implementation and write the tests first; explain with familiar analogies such as the cook.
- 変える：審読を「diffを読んで三問」から「具体例と比喩による一行ずつの説明と一文の復述」に変える。Sprint目標は始めに本人が確定する（Sprint 1は「本人が確定」のまま確定されなかった）。 / Change: review moves from "read the diff and answer three questions" to "a line-by-line walkthrough with a concrete example and an analogy, then a one-sentence restatement". The user confirms the sprint goal at the start (Sprint 1's goal stayed "for the user to confirm").
- 試す：本人の操作を待つ玄界の作業（S6-1）を早めに始め、実装と並行させる。 / Try: start the Genkai work that waits on the user (S6-1) early and run it in parallel with implementation.

<a id="backlog"></a>

## Product backlog

製品目標（2026-12-12に利用者が変更）：複数の研究室または全学の人が使えるserviceにする。その前の研究段階で、同じ会話の中でOSS modelを切り替えても文脈と記憶が続くかを玄界で測り、日英で報告する。

Product goal (changed by the user on 2026-12-12): a service that people across several labs or the whole university can use. Before that, the research phase measures on Genkai whether context and memory carry over when switching OSS models within one conversation, and reports in Japanese and English.

上から順に取ります。既存のIDは過去の記録とtestの注記に合わせて変えません。全ての項目で、[締切を12日から15日に訂正する合成会話](website/index.html#handoff)を使います。最終評価には独立したcaseを使います。

Pull from the top. Existing IDs stay unchanged to match past records and test comments. Every item uses the [synthetic conversation that corrects a deadline from the 12th to the 15th](website/index.html#handoff). Final evaluation uses independent cases.

<a id="pull-order"></a>

2026-12-12に利用者がbacklogを研究段階とservice段階に分け、順序と担当を決め直しました（[決定記録](#decisions)）。2026-12-11の順序はこの表の並びに置き換わります。L1–L3とL4-1〜L4-6は[完了](#done)。

On 2026-12-12 the user split the backlog into a research phase and a service phase and reset the order and authorship (see the [decision log](#decisions)). The table order below replaces the pull order of 2026-12-11. L1–L3 and L4-1 to L4-6 are [done](#done).

担当の書き方 / How authorship is written:

- **本人 / User**：研究の核心。本人がtest・signature・hintから自分で書く。 / Research core. The user writes it personally from the tests, signatures and hints.
- **assistant**：assistantがfileに直接書いてtestを通し、本人が予測・説明つきのdiffの読解・一文の復述で審読する。 / The assistant writes it directly into the files and makes the tests pass; the user reviews it by predicting, reading the diff with the walkthrough and restating it in one sentence.
- **共同 / Shared**：欄に分け方を書く。 / The cell states the split.

<a id="research"></a>

### 研究段階 / Research phase

条件：loopbackだけで待ち受け、tokenは一つ、合成dataだけを使う。保存はmemory storeとJSONLのlogで、DBを使わない。途中で落ちた実行はrunnerがやり直す。実modelの測定はすべて玄界で行い、本人のPCでは合成modelと、既にある `qwen3:8b` でのadapterのsmokeだけを行う。

Conditions: listen on loopback only, with one token and synthetic data only. Storage is the memory store plus JSONL logs, with no database. A run that dies midway is rerun by the runner. Every measurement with real models happens on Genkai; the user's PC runs only synthetic models and an adapter smoke with the `qwen3:8b` already present.

| ID | 問い / Question | 成果物と担当 / Deliverable and author | 完了条件 / Done when |
| --- | --- | --- | --- |
| L4-7 | Aに戻った時、Aは何を読むか。 / What does A read when you switch back? | 共同 / Shared · 本人が純関数 `buildHistory` を書く（核心）。assistantが `Message.RequestID` の記入、`ownedSession`、`TurnService` を書く / The user writes the pure function `buildHistory` (core). The assistant writes the `Message.RequestID` plumbing, `ownedSession` and `TurnService` | 最後の入力が `[user1,answer1,user2,answer2,user3]` と完全一致。失敗・取消の発言と別sessionの目印は含まれない / The final input equals exactly those five IDs. Failed or cancelled messages and a marker from another session are absent |
| L4-8 | 応答が届かなかった利用者はどう結果を知るか。 / How does a user who lost the response learn the outcome? | assistant · 送信・照会・取消・会話再読込の4 route、DTOとdomain値の変換、error envelope、test / The four routes (submit, lookup, cancel, conversation reload), DTO-to-domain mapping, the error envelope and the tests | 合成modelでHTTP経由のA → B → A、再送・競合・busy、切断後の続行、他所有者は404 / A → B → A over HTTP with synthetic models, replay, conflict and busy, continuation after disconnect and 404 for other owners |
| S2-3 | 相手の応答が壊れていたら何を返すか。 / What do you return when the provider's response is broken? | 共同 / Shared · 本人が純関数 `decodeChatResponse` を書く（2026-12-18に本人が担当を変更）。assistantが `ModelClient` を実装するOllama adapterの残り（HTTP、期限、`main.go` への接続）とtestを書く。最初のpackage抽出 `internal/ollama` / The user writes the pure function `decodeChatResponse` (authorship changed by the user on 2026-12-18). The assistant writes the rest of the Ollama adapter implementing `ModelClient` (HTTP, deadline, wiring into `main.go`) and the tests. The first package extraction, `internal/ollama` | fake serverでtimeout・不正JSON・usage欠測・model不一致を検証。本人のPCに既にある `qwen3:8b` で一回のsmoke（新しい取得なし） / A fake server verifies timeout, malformed JSON, missing usage and model mismatch. One smoke with the `qwen3:8b` already on the user's PC, with no new download |
| S4-0 | 他の人のprogramと同じ入口から会話できるか。 / Can you hold the conversation through the entry other programs use? | assistant · 最小CLI。sessionの作成、待機つきの `send`、会話の表示だけ。終了codeは[提案の表](#next-model)に従う / A minimal CLI: session creation, `send` with waiting and conversation display only. Exit codes follow the [proposed table](#next-model) | `httptest` 上の実handlerで、CLI経由のA → B → A（合成model）が通る。tokenが引数にも出力にも現れない / A → B → A with synthetic models passes through the CLI against the real handler under `httptest`. The token appears in neither arguments nor output |
| S6-1 | 共有計算機で自分のjobだけをどう守るか。 / How do you protect only your own job on a shared machine? | 共同 / Shared · assistantが環境調査の点検表とjob scriptを書き、本人が玄界で実行して出力を持ち帰る。assistantが読み解いて記録する / The assistant writes the environment checklist and the job script; the user runs them on Genkai and brings the output back. The assistant interprets and records it | 調査で、GPUの種類とmemory、計算nodeから外へ接続できるか、保存容量、user権限でOllamaを動かせるかが分かる。30分以内のsmoke jobが完了し、環境と消費を記録 / The audit establishes the GPU type and memory, whether compute nodes reach the outside, the storage quota and whether Ollama runs with user privileges. A smoke job completes within 30 minutes with environment and usage recorded |
| S2-1 | この依存を入れると何が一緒に入るか。 / What else arrives with this dependency? | 共同 / Shared · assistantがS6-1の結果から系統の異なるOSS modelを二つ提案し、実際のlicense文を確認する。本人が選んで取得を許可する / From the S6-1 results the assistant proposes two OSS models from different families and checks the actual license texts. The user selects them and approves the download | [技術構成](#stack)の表にversion・license・digest・参照日を記録 / Version, license, digest and access date recorded in the [technology stack](#stack) table |
| P1 | 実modelで、同じ会話のA → B → Aは通るか。 / Does A → B → A pass in one conversation with real models? | 共同 / Shared · assistantがjob scriptを書き、本人が玄界で実行する / The assistant writes the job script and the user runs it on Genkai | 許可済みの二つのmodelで、HTTP経由の同じ会話のA → B → Aが玄界で通る。各turnでmodelに渡した入力と回答を記録する。これが原型の完成 / With the two authorized models, A → B → A in one conversation over HTTP passes on Genkai. The input given to the model and its reply are recorded for each turn. This completes the prototype |
| S3-1 | 二つのprocessはどう約束を共有するか。 / How do two processes share a contract? | assistant · Goのclient、Pythonのworker、全操作、契約fixture。契約の内容は本人が決める / The Go client, the Python worker, every operation and the contract fixtures. The user decides the contract | 同じ契約fixtureをGo側とworker側の両方で検証 / The same contract fixtures verified on both the Go and worker sides |
| S3-2 | 「意味が近い」をどう計算するか。 / How is "similar in meaning" computed? | 本人 / User · 固定embedderでのingestとsearch / Ingest and search with a pinned embedder | 合成の事実を検索でき、別scopeの記憶は0件 / Synthetic facts are retrieved, and other scopes return nothing |
| S3-3 | Mem0は訂正をどう扱うか。 / How does Mem0 treat a correction? | 本人 / User · Mem0経由のingestと出典mapping / Ingest through Mem0 with source mapping | 12日から15日への訂正後、有効な記憶は1件で出典は `user2` / After correcting the 12th to the 15th, one current memory remains with source `user2` |
| S2-2 | 同じ文は何tokenになるか。 / How many tokens is this sentence? | 本人 / User · 合成文での予測と、玄界での `prompt_eval_count` の観測記録 / Predictions for synthetic text and the `prompt_eval_count` observed on Genkai | 予測と観測の差を説明でき、model digestと設定を記録 / The gap between prediction and observation is explained, with model digest and settings recorded |
| S2-4 | 履歴が入り切らない時、黙って切ってよいか。 / May history be cut silently when it does not fit? | assistant · 送信前の予算検査 / A preflight budget check | 超過は明示的な失敗になり、事前の数とruntimeの数の差を記録 / Overflow is an explicit failure, and preflight versus runtime counts are recorded |
| S3-4a | 履歴を全部渡す、直近だけ渡す、要約して渡す。訂正を覚えているのはどれか。 / Pass the whole history, only the recent turns, or a summary: which one keeps the correction? | 本人 / User · memory storeのまま、完全履歴・直近N turn・逐次要約の3方式を切り替えるcontext policy。assistantが測定scriptとtestを書き、本人が玄界で実行する / A context policy selecting among full history, the last N turns and a rolling summary, on the memory store. The assistant writes the measurement script and the tests, and the user runs them on Genkai | 許可済みのmodelで、同じ合成case・同じ予算で3方式が動く。方式ごとに入力token数、選んだsourceと省略、返答が訂正後の日付（15日）を答えたかを記録する。開発用の一回の観測として報告し、最終評価の結果にしない。これが最初の実測 / All three run with authorized models on the same synthetic cases and budget. Per policy, record the input tokens, the selected sources and omissions, and whether the reply gives the corrected date (the 15th). Reported as a single development observation, not as a final-evaluation result. This is the first measurement |
| S3-4 | 要約を要約し続けると何が失われるか。 / What is lost when summaries are summarized again? | 本人 / User · Mem0方式を加え、完全履歴・逐次要約・Mem0の3方式を切り替えるcontext policy / Adding the Mem0 policy, so the context policy selects among full history, rolling summary and Mem0 | 同じcase・予算で3方式が動き、選んだsourceと省略を記録 / All three run on the same case and budget, recording selected sources and omissions |
| S5-1 | この結果はどのcodeとmodelから出たか。 / Which code and model produced this result? | assistant · hashを計算してmanifestを出力する処理とrunnerのCLI。manifestの項目は本人が決める / Hash computation, manifest output and the runner CLI. The user decides the manifest contents | manifestからcode・model・設定・caseを特定できる / Code, model, configuration and case are identifiable from the manifest |
| S5-2 | 途中で止まった実行をどこから再開するか。 / Where does an interrupted run resume? | assistant · 再開できる再生処理 / Resumable replay | 中断と再開の後も結果が重複・欠落しない / Results neither duplicate nor go missing after interruption and resume |
| S5-3 | この1秒は何に使われたか。 / What was this second spent on? | assistant · 段階別の計測と欠測理由の出力 / Per-stage measurements and missing-data reasons | fakeに与えた既知の遅延とtoken数が出力と一致 / Known delays and token counts given to fakes match the output |
| S5-4 | 完了した例だけで平均してよいか。 / May you average only the completed runs? | 本人 / User · JSONLからCSVへの集計 / Aggregation from JSONL to CSV | 小さな例の手計算と集計結果が一致し、未到達probeが分母に残る / A hand-calculated small example matches the aggregate, and unreached probes stay in the denominator |
| S6-2 | 結果を見てから基準を変えるとなぜいけないか。 / Why not change the criteria after seeing results? | 本人 / User · case・rubric・条件・統計手法の固定。評価の規模もここで決める / Frozen cases, rubric, conditions and statistical method. The size of the evaluation is decided here too | 固定物のhashをmanifestに記録 / Hashes of the frozen items recorded in the manifest |
| S6-3 | jobの時間切れで何を失うか。 / What is lost when a job runs out of time? | 共同 / Shared · assistantがjob scriptを書き、本人が玄界で開発pilot、続いて最終実行を行う / The assistant writes the job scripts; the user runs the development pilot and then the final execution on Genkai | pilotの失敗・欠測・実行条件を記録。予定した全runについて、完了または欠測理由がある / Pilot failures, missing data and conditions are recorded. Every scheduled run is either complete or has a recorded missing-data reason |
| S6-4 | この差は偶然ではないと言えるか。 / Can you say this difference is not chance? | 本人 / User · 採点と分析 / Scoring and analysis | 方式名を隠した採点、二重採点の一致度、case単位の区間を報告 / Scoring blind to policy, agreement on the double-scored subset and case-level intervals are reported |
| S6-5 | 他の人が同じ結果を出せるか。 / Can someone else reproduce this? | 共同 / Shared · assistantが日英報告を書き、本人が内容と数値を確認する / The assistant writes the bilingual report. The user verifies its content and numbers | manifestから報告の数値を追跡でき、欠測・失敗・未達を含む / Reported numbers trace to the manifest, including missing data, failures and unmet targets |

**段階の受入 / Phase acceptance:** 玄界で、許可済みのmodelによる同じ会話の切替が通る。同じcase・予算で3方式を比べ、manifestとcase・rubricのhashから結果を追跡できる。欠測・失敗・未達を再現手順とともに日英で報告する。 / On Genkai, switching within one conversation passes with authorized models. The three policies are compared on the same cases and budget, and results trace to the manifest and the case and rubric hashes. Missing data, failures and unmet targets are reported in Japanese and English with reproduction steps.

<a id="service"></a>

### service段階 / Service phase

2026-12-12に利用者が、ここは方向だけを記録し、研究段階の報告が出て配備先が決まってから設計を詰めると決めました。その時に項目・順序・担当を決めます。元の項目の問い・成果物・完了条件の全文は `git show 523cca8:PLAN.md` にあります。

On 2026-12-12 the user decided to record only the direction here and to work out the design once the research report is out and the deployment target is known. Items, order and authorship are set then. The full questions, deliverables and done criteria of the original items are in `git show 523cca8:PLAN.md`.

| 主題 / Topic | 元の項目 / Original items | 方向 / Direction |
| --- | --- | --- |
| 永続化と再起動時の回復 / Persistence and restart recovery | S2-5〜S2-8 | PostgreSQL（利用者、2026-12-12）。memory版と同じ契約testを通す。SQLiteの案は取り下げ。[再起動時の判定](#restart)は提案のまま / PostgreSQL (user, 2026-12-12), passing the same contract suite as the memory store. The SQLite proposal is withdrawn. The [restart decisions](#restart) remain a proposal |
| 推論の並行処理 / Concurrent inference | 新規 / New | vLLMのadapterを加える（利用者、2026-12-12）。`ModelClient` は変えない / Add a vLLM adapter (user, 2026-12-12), leaving `ModelClient` unchanged |
| 配備先 / Deployment target | 新規 / New | まず玄界、後に学内の機械で大きなmodelを動かす（利用者の報告、2026-12-12）。機械は未定 / Genkai first, later large models on on-premises machines (user-reported, 2026-12-12). The machines are not decided |
| 利用者ごとの認証 / Per-user authentication | L4-10 | 呼出し側ごとのtokenから始める。学内の認証基盤を使うかは設計時に決める / Start from per-caller tokens. Whether to use the campus identity system is decided at design time |
| 濫用の上限と監査log / Abuse limits and audit log | L4-11 | 利用者ごとの上限、429、秘密を含まない監査log / Per-user limits, 429 and an audit log without secrets |
| 停止処理 / Shutdown | L4-9 | 新規受理を止め、進行中turnを終端にする。前半のassistant版 `server.go` がある / Stop admission and settle active turns. The assistant's earlier `server.go` covers the first half |
| 保存dataの保護 / Protecting stored data | S2-9 | 権限、backup、暗号化するかどうか / Permissions, backups and whether to encrypt |
| 記憶の回復・隔離・削除・外向き遮断・注入への備え / Memory recovery, isolation, deletion, outbound blocking and injection defenses | S3-5〜S3-9 | 他人に開く前に必要 / Needed before opening to other people |
| 完全なCLI、他のprogramからの利用、安全性の点検 / Full CLI, use from other programs and the security review | S4-1〜S4-9 | 最小CLI（S4-0）を広げる。安全性の点検は他人に開く前の関門 / Extend the minimal CLI (S4-0). The security review gates opening to other people |
| 旧版からの復元 / Restore from a previous version | S5-5 | 永続化の後 / After persistence |
| 研究UI / Research UI | S7-1〜S7-8 | React + TypeScript + Vite + Mantine（利用者、2026-11-08） / React + TypeScript + Vite + Mantine (user, 2026-11-08) |
| 第三者UI / Third-party UI | U1 | 必要な時だけ / Only when needed |

<a id="decisions"></a>

## 決定記録 / Decision log

「利用者」は利用者の決定、「提案」はassistantの提案で未確定です。決定した事項は対応するbacklog項目の型・testに反映します。

"User" marks the user's decision and "proposal" marks an unconfirmed assistant proposal. Settled decisions are reflected in the types and tests of the matching backlog item.

### 方向 / Direction

- 2026-12-12 利用者（目標と段階）：目標は、複数の研究室または全学の人が使うservice。後に学内の機械で大きなmodelを動かし、まず玄界を使う。先に研究結果（原型、実測、最終評価、報告）を出し、その後に他の人へ開く。service段階はいまは方向だけを記録し、研究段階の報告が出て配備先が決まってから設計を詰める。projectは年ごとの更新で決まった終点がなく、本人の時間は月30時間。これにより「多人数の本番運用」は範囲外でなくなる。 / User (goal and phases): the goal is a service used by people across several labs or the whole university. Large models will later run on on-premises machines, with Genkai used first. Research results (prototype, measurement, final evaluation, report) come first, and opening to other people follows. For now the service phase records only its direction; its design is worked out once the research report is out and the deployment target is known. The project renews yearly with no fixed end, and the user has 30 hours a month. Multi-user operation is therefore no longer out of scope.
- 2026-12-12 利用者（研究段階の設計）：保存はmemory storeとJSONLのlogで、DBを使わない。SQLiteの案は取り下げ、service段階でPostgreSQLを使う。推論は研究段階がOllamaで、service段階でvLLMのadapterを加える。実modelの測定はすべて玄界で行う。本人のPCでは合成modelと、既にある `qwen3:8b` でのadapterのsmokeだけを行い、新しいmodelを取得しない。玄界で使うmodelは環境調査（S6-1）の後に選ぶ。玄界ではassistantがjob scriptと点検表を書き、本人が自分で実行する。順序は[研究段階](#research)の表のとおり。2026-12-11の二つの決定のうち、原型を先にすることと実測を早く取ることは残り、項目の順序、localのmodelでの原型、L4-9〜L4-11とS2-5以降の位置は置き換わる。 / User (research-phase design): storage is the memory store plus JSONL logs, with no database. The SQLite proposal is withdrawn and the service phase uses PostgreSQL. Inference uses Ollama in the research phase, and a vLLM adapter is added in the service phase. Every measurement with real models happens on Genkai. The user's PC runs only synthetic models and an adapter smoke with the `qwen3:8b` already present, and downloads no new model. Models for Genkai are selected after the environment audit (S6-1). On Genkai the assistant writes the job scripts and checklists and the user runs them personally. The order follows the [research phase](#research) table. Of the two decisions of 2026-12-11, building the prototype first and measuring early remain; the item order, the prototype on local models and the position of L4-9 to L4-11 and S2-5 onwards are replaced.
- 2026-12-12 利用者（分担）：本人が自分で書くのは研究の核心9項目（L4-7の `buildHistory`、S2-2、S3-4a、S3-2、S3-3、S3-4、S5-4、S6-2、S6-4）。test・signature・hintから先に自分で書き、20分進まなければ次の段のhintを求める。それ以外はassistantがfileに直接書いてtestを通し、本人は予測、diffの読解、三問への回答で審読する。Goの実装は読めて説明でき直せること、安全は脅威の一覧と各testが何を示すかを理解することを目標にする。設計の決定、依存と取得の許可、遠隔実行は本人のまま。置き換えた規則：2026-11-27の「初めて出る型や概念は本人が書く」と「middlewareも本人が書く」、2026-12-09・12-10の「assistantが参考codeを会話内で示し、本人がfileに打ち込む」、2026-12-11の「本人が一度書いた型に近い部分は関数一つ分をまとめて示す」。 / User (authorship): the user personally writes the nine research-core items (`buildHistory` in L4-7, S2-2, S3-4a, S3-2, S3-3, S3-4, S5-4, S6-2 and S6-4), writing first from tests, signatures and hints and asking for the next level of hint after 20 minutes without progress. The assistant writes everything else directly into the files and makes the tests pass; the user reviews it by predicting, reading the diff and answering three questions. The aim for the Go implementation is to read, explain and modify it, and for security to understand the threat list and what each test shows. Design decisions, approval of dependencies and downloads, and remote execution stay with the user. Rules replaced: from 2026-11-27, "the user writes the first instance of every pattern and concept" and "the user writes the middleware"; from 2026-12-09 and 12-10, "the assistant shows reference code in chat and the user types it into the files"; from 2026-12-11, "for code close to a pattern the user has already written, show a whole function at once".
- 2026-12-18 利用者（Mem0の時期）：Mem0の接続（S3-1〜S3-3）をP1の直後に前倒しし、S2-2、S2-4、S3-4a、S3-4はその後に取る。Mem0を早く確かめるため。置き換えた順序：2026-12-11の「原型の後はS2-2 → S2-4 → S3-4a」。基線（Mem0なしの3方式）の実測はその分遅れる。Mem0、Python worker、Qdrant、embedderの導入はそれぞれ本人の許可が要る / User (Mem0 timing): Mem0 integration (S3-1 to S3-3) moves to right after P1, and S2-2, S2-4, S3-4a and S3-4 follow. Reason: to check Mem0 early. Order replaced: from 2026-12-11, "after the prototype, S2-2 → S2-4 → S3-4a". The baseline measurement (the three policies without Mem0) is delayed accordingly. Installing Mem0, the Python worker, Qdrant and an embedder each needs the user's approval.
- 2026-12-17 利用者（審読）：審読する項目では、三問の代わりに、assistantが具体的な例と比喩を使ってdiffを一行ずつ説明し、本人が最も大事な一点を一文で復述する。L4-7の審読で三問がうまく働かなかったため。置き換えた規則：2026-12-12の「本人が自分の言葉で三問に答える」。 / User (review): for reviewed items, instead of three questions the assistant walks through the diff line by line with a concrete example and an analogy, and the user restates the most important point in one sentence. The three questions did not work well in the L4-7 review. Rule replaced: from 2026-12-12, "the user answers three questions in their own words".
- 2026-12-12 観測（assistant）：本人のPCにOllama 0.40.21と `qwen3:8b`（ID `500a1f067a9f`、5.2 GB）が既にある。導入は本書に記録されていなかった。licenseはS2-3のsmokeの前に確認して[技術構成](#stack)に記録する。 / Observation (assistant): the user's PC already has Ollama 0.40.21 and `qwen3:8b` (ID `500a1f067a9f`, 5.2 GB). Their installation was not recorded in this file. Their licenses are verified and recorded in the [technology stack](#stack) before the S2-3 smoke.
- 2026-12-12 見積り（assistant、約束ではない）：玄界での原型は2027年1月中旬、最初の実測は1月末から2月、報告は2027年4〜5月。月30時間、核心の項目に約4時間、審読する項目に約1時間と置いた。 / Estimate (assistant, not a commitment): the prototype on Genkai in mid-January 2027, the first measurement from late January to February, and the report in April or May 2027, assuming 30 hours a month, about four hours per core item and one hour per reviewed item.
- 2026-12-11 利用者：原型を先にする。原型は、許可済みのlocal OSS modelでHTTP経由の同じ会話のA → B → Aが通ること（S2-3の受入）。順序は[取る順序](#pull-order)のとおりで、S1の受入（L4-9〜L4-11）は原型の後になる。条件（提案）：loopbackだけで待ち受け、合成dataとmemory storeで動かす。OllamaとmodelはS2-1で本人が選んで導入を許可するまで入れない。S2-1では原型に要るOllamaとmodelを先に選び、SQLite driverはS2-5の前に選んでもよい（提案）。完成時期はassistantの見積りで、週1項目なら2027-01-05前後、年末年始を含めると1月中旬。約束ではない。 / User: build the prototype first. The prototype is A → B → A in one conversation over HTTP with authorized local OSS models (the acceptance of S2-3). The order follows the [pull order](#pull-order), and the S1 acceptance (L4-9 to L4-11) comes after the prototype. Conditions (proposal): listen on loopback only and run on synthetic data with the memory store. Ollama and models are not installed until the user selects them and approves installation at S2-1. At S2-1, select Ollama and the models the prototype needs first; the SQLite driver may be selected later, before S2-5 (proposal). The completion date is the assistant's estimate: around 2027-01-05 at one item a week, or mid-January with the year-end holidays. It is not a commitment.
- 2026-12-11 利用者：原型の後、S1の受入（L4-9〜L4-11）より先に文脈方式の実測を取る。順序は S2-2 → S2-4 → S3-4a。S3-4aは完全履歴・直近N turn・逐次要約の3方式で、memory storeのまま動かし、Mem0・worker・SQLiteを使わない。Mem0を含む比較はS3-4に残す。理由：切替後に文脈が続くかを、実モデルの数値で早く確かめるため。条件：合成dataだけを使う。実行前にcase・予算・採点を固定する。結果は開発用の一回の観測として報告し、最終評価の結果にしない。進め方も速める（[進め方](#how-we-work)の「速度」）。L4-9〜L4-11とS2-5以降はS3-4aの後に取る。 / User: after the prototype, take a measured comparison of context policies before the S1 acceptance (L4-9 to L4-11). The order is S2-2 → S2-4 → S3-4a. S3-4a compares full history, the last N turns and a rolling summary on the memory store, without Mem0, the worker or SQLite. The comparison that includes Mem0 stays in S3-4. Reason: to check early, with numbers from real models, whether context carries over after a switch. Conditions: synthetic data only. Cases, budget and scoring are fixed before the run. Results are reported as a single development observation, not as final-evaluation results. The pace is also sped up (see "Pace" under [How we work](#how-we-work)). L4-9 to L4-11 and S2-5 onwards are pulled after S3-4a.
- 2026-12-09 利用者：1週間のSprintによる敏捷開発。文書はREADME、PLAN、AGENTS、LICENSEに絞る。 / User: agile development in one-week sprints. Documentation is limited to README, PLAN, AGENTS and LICENSE.
- 2026-11-27 利用者の報告：教員の方針は、まずCLIとAPIで検証し、UIはその後（S7）。他の人のprogramも同じHTTP・JSONのAPIを呼ぶ。言語別SDKは作らず、OpenAPI fileを一つ保つ（提案）。OpenAI互換routeは置かない。 / User-reported supervisor direction: verify through the CLI and API first, and add the UI afterwards (S7). Other people's programs call the same HTTP and JSON API. No per-language SDKs; keep one OpenAPI file (proposal). No OpenAI-compatible route.
- 2026-11-27 利用者：安全対策を層ごとに置き、各対策にtestを付ける。何を守りどこまで行うかは本人が決め、middlewareも本人が書く。 / User: layer the security controls, each with a test. The user decides what to protect and how far, and writes the middleware.
- 2026-11-18 利用者：Goは段階的にmodule化する。L4までは一つのprocessで受け入れ、adapterなど実際の境界が必要になった時にpackageを抽出する（最初はS2-3）。 / User: incremental Go modularization. Accept through L4 in one process, and extract packages when a concrete boundary such as an adapter appears (first at S2-3).
- 2026-11-08 利用者：研究UIはReact + TypeScript + Vite + Mantine、独自CSSなし。導入とversion固定は未許可。 / User: the research UI uses React + TypeScript + Vite + Mantine without handwritten CSS. Installation and version pinning are not yet authorized.
- 2026-11-06 利用者：A案（Go bridge + Ollama + Mem0 OSS）。教員の承認、玄界のaccountと計算枠は利用者の報告。 / User: Route A (Go bridge + Ollama + Mem0 OSS). Supervisor approval and the Genkai account and allocation are user-reported.
- 2026-11-02 利用者：選定toolはOSS必須で、localで動くこと。本projectはMIT。 / User: selected tools must be OSS and run locally. The project is MIT-licensed.
- 範囲外：一般向けSaaS、file RAG、agent tools、商用API、fine-tuning。多人数の運用は2026-12-12にservice段階の目標になった。学内の認証基盤を使うかはservice段階の設計時に決める。 / Out of scope: a public SaaS, file RAG, agent tools, commercial APIs and fine-tuning. Multi-user operation became the service-phase goal on 2026-12-12. Whether to use the campus identity system is decided when the service phase is designed.

<a id="stack"></a>

### 技術構成 / Technology stack

| 層 / Layer | 選択 / Choice | 状態 / Status |
| --- | --- | --- |
| Application | Goの標準package。ORM・web frameworkなし / Go standard packages; no ORM or web framework | 使用中 / In use |
| 正本保存 / Authoritative storage | 研究段階：memory storeとJSONLのlog。service段階：PostgreSQL / Research phase: the memory store and JSONL logs. Service phase: PostgreSQL | 利用者（2026-12-12）。PostgreSQLのversionとdriverは未選定 / User (2026-12-12). The PostgreSQL version and driver are not selected |
| 推論 / Inference | 研究段階：Ollama HTTP adapter。service段階：vLLMのadapterを追加。provider型をapplicationに出さない / Research phase: Ollama HTTP adapter. Service phase: add a vLLM adapter. Provider types stay out of the application | 利用者（A案、2026-12-12） / User (Route A, 2026-12-12) |
| 記憶 / Memory | Python worker + Mem0 OSS `Memory`、Qdrant local mode。cloud clientは使わない / Python worker + Mem0 OSS `Memory` with Qdrant local mode; no cloud client | 利用者（A案） / User (Route A) |
| CLI | Goの `flag` と `net/http`、serverの `bridge` と独立したprogram `bridgectl`（2026-12-21に本人が決定。以前の提案は一つのbinary）。研究段階は最小CLI（S4-0） / Go `flag` and `net/http`; a program `bridgectl` separate from the server `bridge` (decided by the user on 2026-12-21; the earlier proposal was one binary). The research phase has the minimal CLI (S4-0) | 構成は決定 / Layout decided |
| 研究UI / Research UI | React + TypeScript + Vite + Mantine | 利用者、service段階 / User; service phase |
| 実験 / Experiments | Go runner、JSONL・CSV、versioned JSON設定。CLIと同じclientを使う / Go runner, JSONL and CSV, versioned JSON configuration, using the CLI's client | 提案、S5 / Proposal; S5 |

Go moduleに第三者の依存はまだありません。選定時に、version、license、hash、参照日をこの表の下に記録します（S2-1ほか）。2026-12-12の観測：本人のPCにOllama 0.40.21と `qwen3:8b`（ID `500a1f067a9f`）がある。 / The Go module has no third-party dependencies yet. When one is selected, record its version, license, hash and access date below this table (S2-1 and later). Observed on 2026-12-12: the user's PC has Ollama 0.40.21 and `qwen3:8b` (ID `500a1f067a9f`).

2026-12-22 S2-1：利用者がassistantの三案から、玄界で使う二つのmodelとしてQwen3.8とGemma 4を選んだ。取得（Ollamaを含め約40 GB）は同日に利用者が許可し、玄界での完了を報告した。licenseはOllama registryの配布物に入っている全文を参照し、Hugging Faceの表示とも一致した（参照日2026-12-22）。大きさは配布物の合計で、実行時のmemoryではない。

2026-12-22 S2-1: from three options proposed by the assistant, the user chose Qwen3.8 and Gemma 4 as the two models for Genkai. The user approved the download (about 40 GB including Ollama) and reported it finished on Genkai the same day. The licenses were read from the full text shipped in the Ollama registry packages and match the Hugging Face labels (accessed 2026-12-22). Sizes are package totals, not memory use at run time.

| 対象 / Item | version | license | 大きさ / Size | digest（SHA-256） |
| --- | --- | --- | --- | --- |
| Model A | `qwen3.8:27b-q4_K_M` | Apache 2.0 | 17.7 GB | `25b843619e944cd0ae6069f94ff4e5e26a16e109ccbc0a66a0f05979ed70098e` |
| Model B | `gemma4:31b-it-q4_K_M` | Apache 2.0 | 20.4 GB | `17ba34c06c801ba22f6047bab21ced9429c6d43e0e42ecf339b0f3e5a61e8d97` |
| 推論runtime / Inference runtime | [Ollama v0.40.25](https://github.com/ollama/ollama/releases/tag/v0.40.25) `ollama-linux-amd64.tar.zst` | MIT | 1.8 GB | `48dae470e2cf4a5d42d36dcf8a9364facef4bd277bf2a7a5e7518a9991d4ef99` |

<a id="turn-states"></a>

### Turnの状態 / Turn states

状態名は `accepted`、`generating`、`answer_saved`、`memory_pending`、`complete`、`failed`、`cancelled`、`recovery_required` の8つです。`running` や `pending` のような別名を作りません。sessionの削除中・削除済みは別の型です（L4-1、L4-2で実装済み）。

The eight state names are `accepted`, `generating`, `answer_saved`, `memory_pending`, `complete`, `failed`, `cancelled` and `recovery_required`. No aliases such as `running` or `pending`. Session deleting and deleted use a separate type (implemented in L4-1 and L4-2).

```mermaid
stateDiagram-v2
    [*] --> accepted
    accepted --> generating
    accepted --> cancelled
    accepted --> failed: executor refused before generation
    generating --> answer_saved
    generating --> failed
    generating --> cancelled
    generating --> recovery_required
    answer_saved --> memory_pending
    answer_saved --> complete: no derived update
    memory_pending --> complete
    memory_pending --> recovery_required
    recovery_required --> memory_pending
    recovery_required --> failed: owner closes unresolved unsaved turn
```

保存済みの回答を再生成しません。取消は最善努力で、保存済みの回答を取り消しません。 / A saved answer is never regenerated. Cancellation is best effort and does not undo a saved answer.

### Turnの受理と実行 / Turn admission and execution

- 2026-11-20 利用者（再送の同一性）：同じsessionで同じrequest IDの要求は、schema version・model ID・本文が完全に一致する時だけ同一で、既存turnを返す。空白・改行・大小文字の違いも変更で、409 conflict。正規化やhashは使わない（S2で再検討）。比較の前に要求を検証する。終端turnへの同一再送は元の終端状態を返す。 / User (replay equality): two requests with the same request ID in one session are the same only when schema version, model ID and text match exactly, and the existing turn is returned. Whitespace, line-break or case differences are changes and give 409 conflict. No normalization or hash (revisit in S2). Validate before comparing. An identical replay of a terminal turn returns its original terminal state.
- 2026-11-20 利用者：`Turn` は値として扱う。状態を変えるmethodは新しい値を返し、storeは排他区間でだけ値を置き換える。 / User: `Turn` is a value. Methods that change state return a new value, and the store replaces its value only inside its critical section.
- 2026-11-29 利用者（revisionと会話順）：応答の `revision` は原文版 `source_revision`。session作成時に1で、user・assistant messageを一件追記するごとに1増える。会話順はstoreがsession内で1から振る `Seq` で、`CreatedAt` は表示用。受理は一つの排他区間で、session、再送、処理中turnの順に確認し、全てを検証してから一度に書く。拒否された要求は何も書かない。 / User (revision and order): the response `revision` is the source revision `source_revision`, 1 at session creation and advancing by one per appended user or assistant message. Conversation order is `Seq`, numbered from 1 per session by the store; `CreatedAt` is for display. Admission is one critical section that checks the session, then replay, then an active turn, and validates everything before writing it together. A refused request writes nothing.
- 2026-12-02 L4-4（利用者がA–Gを承認）：A turnとmessageは `MemorySessionStore` の `mu` 一つで守る。B `AdmitTurn(sessionID string, request CreateTurnRequest, messageID string, now time.Time) (AdmitResult, error)`、message IDは排他区間の外で作り再送なら捨てる。C `AdmitResult{Turn, Message, Revision, Replayed}`。D `ErrSessionNotFound`、`ErrSessionBusy`、変更payloadは `ErrTurnRequestConflict`。E `Message.Seq uint64`。F 終端でない全状態（`recovery_required` を含む）が処理中。G 所有者確認はhandler、storeはPrincipalを知らない。test用に `Messages(sessionID) []Message` がcopyを返す。 / L4-4 (user approved A–G): A turns and messages live in `MemorySessionStore` under its single `mu`. B `AdmitTurn(sessionID string, request CreateTurnRequest, messageID string, now time.Time) (AdmitResult, error)`; the message ID is created outside the critical section and discarded on replay. C `AdmitResult{Turn, Message, Revision, Replayed}`. D `ErrSessionNotFound`, `ErrSessionBusy`, and `ErrTurnRequestConflict` for a changed payload. E `Message.Seq uint64`. F every non-terminal state, including `recovery_required`, is active. G the handler checks ownership, and the store does not know the Principal. For tests, `Messages(sessionID) []Message` returns a copy.
- 2026-12-02 L4-5：H（利用者）待機数の上限はstoreが `AdmitTurn` と同じ排他区間で全sessionの `accepted` を数え、超過は何も書かず `ErrExecutorFull`（後にHTTP 503）。以下I–Kは利用者が承認。I worker一つ、待機上限は引数（testでは2、正式値はL4-9）。J storeに `StartGenerating`、`CommitAnswer`、`FailTurn`。K executorは `NewExecutor`（作成時にworker起動）、`Submit`、`Close`（新規を断り、待機中を処理し、全workerを待つ）。形：`NewMemorySessionStoreWithLimit(maxWaiting int)` は1未満を拒否、`ErrTurnNotFound`、`ErrExecutorClosed`、`GetTurn`。`CommitAnswer` は `generating` の時だけassistant messageを追加し、revisionを1増やし `complete` にする。空の回答は何も書かない。 / L4-5: H (user) the store counts `accepted` turns across sessions inside the `AdmitTurn` critical section, and overflow writes nothing and returns `ErrExecutorFull` (HTTP 503 later). The user approved I–K. I one worker, with the waiting bound as an argument (2 in tests; production value at L4-9). J the store gains `StartGenerating`, `CommitAnswer` and `FailTurn`. K the executor offers `NewExecutor` (starting workers on creation), `Submit` and `Close` (refusing new work, finishing queued turns and waiting for every worker). Shapes: `NewMemorySessionStoreWithLimit(maxWaiting int)` rejects values below 1, plus `ErrTurnNotFound`, `ErrExecutorClosed` and `GetTurn`. `CommitAnswer` appends the assistant message, advances the revision and moves to `complete` only from `generating`. An empty answer writes nothing.
- 2026-12-08 L4-6：L（利用者）期限は `generating` への遷移時から数える。期限はmodelの生成時間を測り、queueの待ちはHで別に抑えるため。M（利用者）期限後の `CommitAnswer` は同じ排他区間でturnを `failed` にする。二段階では間に入った取消が `cancelled` で勝つため。以下N–Tは利用者が承認。N `NewExecutor` に `generationTimeout time.Duration`、0以下を拒否。O executorが `deadline` を一度計算し、`StartGenerating(sessionID, requestID, deadline)` で `Turn.Deadline` に記録、同じ値で `context.WithDeadline`。P `now` が `Deadline` 以上なら `ErrGenerationDeadline`、messageは書かない。Q storeの `CancelTurn(sessionID, requestID) (Turn, error)` は `accepted`・`generating` を `cancelled` にし、他の状態では何も変えず現在のturnと `nil` を返す。R executorの `Cancel` は `CancelTurn` の後、`cancelled` になったturnのctxを取り消す。S storeは時刻を引数で受け取り、executorは実時計と短い期限でtestする。T 失敗turnのuser messageをmodel入力から除くのはL4-7。testから加えた形：`StartGenerating` はzeroの期限を拒否し何も変えない。 / L4-6: L (user) the deadline counts from the move to `generating`, because it measures generation time and queue waiting is bounded separately by H. M (user) a `CommitAnswer` after the deadline marks the turn `failed` in the same critical section, because with two steps a cancel slipping in between would win as `cancelled`. The user approved N–T. N `NewExecutor` gains `generationTimeout time.Duration` and rejects values at or below zero. O the executor computes `deadline` once, records it in `Turn.Deadline` via `StartGenerating(sessionID, requestID, deadline)` and builds `context.WithDeadline` from the same value. P `now` at or after `Deadline` returns `ErrGenerationDeadline` and writes no message. Q the store's `CancelTurn(sessionID, requestID) (Turn, error)` moves `accepted` or `generating` to `cancelled`; from other states it changes nothing and returns the current turn with `nil`. R the executor's `Cancel` calls `CancelTurn`, then cancels the context of a turn that became `cancelled`. S the store receives times as arguments; executor tests use the real clock with short deadlines. T omitting failed turns' user messages from model input belongs to L4-7. Added by the tests: `StartGenerating` refuses a zero deadline and changes nothing.
- 2026-12-10 L4-7（利用者がU–Yを承認）：履歴は完了済みのuser・assistantの対を会話順に並べ、今回の発言を一度だけ加える。元の発言と訂正の両方を残す。失敗・取消turnのuser messageは記録に残し、model入力から除く。U `Message` に `RequestID string`、`AdmitTurn` と `CommitAnswer` がturnのrequest IDを入れる。V 純関数 `buildHistory(messages []Message, states map[string]TurnState, currentRequestID string) []Message` は、turnが `complete` のmessageと今回のturnのuser messageだけを `Seq` 順に残し、`StartGenerating` が排他区間内で呼ぶ。処理中のturnがあるとsessionはbusyなので、`complete` だけで足りる。W 認可は関数 `ownedSession(store *MemorySessionStore, principal Principal, sessionID string) (Session, error)` に置き、不存在と他所有者は同じ `ErrSessionNotFound`。storeはPrincipalを知らないまま（G）。X use case `TurnService{store, executor}` の `Submit(principal Principal, sessionID string, request CreateTurnRequest, now time.Time) (AdmitResult, error)` は、所有者確認、排他区間外でのmessage ID作成、`AdmitTurn`、再送ならそのまま返す、それ以外は `executor.Submit` の順。Y 受理後に `executor.Submit` が失敗したら `FailTurn` でturnを `failed` にしてerrorを返す。sessionが永久にbusyにならないため。testで既存の状態図と衝突したため、利用者が状態図に `accepted → failed`（生成前にexecutorが拒否）を加えることを選んだ（選択A）。`cancelled` は明示の取消だけを表し、系の故障と混ぜない。 / L4-7 (user approved U–Y): history is the completed user and assistant pairs in conversation order, followed once by the current message. Both the original statement and the correction stay. User messages of failed or cancelled turns stay recorded and are omitted from model input. U `Message` gains `RequestID string`, filled with the turn's request ID by `AdmitTurn` and `CommitAnswer`. V the pure function `buildHistory(messages []Message, states map[string]TurnState, currentRequestID string) []Message` keeps, in `Seq` order, only messages whose turn is `complete` plus the current turn's user message, and `StartGenerating` calls it inside its critical section. Checking `complete` alone suffices, because any active turn makes the session busy. W authorization lives in the function `ownedSession(store *MemorySessionStore, principal Principal, sessionID string) (Session, error)`; missing and foreign-owned sessions both give `ErrSessionNotFound`, and the store still does not know the Principal (G). X the use case `TurnService{store, executor}` offers `Submit(principal Principal, sessionID string, request CreateTurnRequest, now time.Time) (AdmitResult, error)`: check ownership, create the message ID outside the critical section, call `AdmitTurn`, return a replay as is, and otherwise call `executor.Submit`. Y when `executor.Submit` fails after admission, `FailTurn` marks the turn `failed` and the error is returned, so the session never stays busy forever. Because the tests showed this conflicted with the state diagram, the user chose to add `accepted → failed` (the executor refused before generation) to the diagram (option A). `cancelled` means an explicit cancel only and is not mixed with system failures.

<a id="api"></a>

### API

実装済み：`GET /health`（公開）と、Bearer認証が必要な `GET /v1/models`、`POST /v1/sessions`、`GET /v1/sessions`、`GET /v1/sessions/{id}`。session作成の本文は `{"schema_version":"1","policy_id":"full-history-v1"}` で、未知のfieldと4096 byte超を拒否する。存在しないsessionと他所有者のsessionは同じ404。storeはmemoryのみで、再起動で消える。

Implemented: public `GET /health`, and `GET /v1/models`, `POST /v1/sessions`, `GET /v1/sessions` and `GET /v1/sessions/{id}`, which require Bearer authentication. The session-creation body is `{"schema_version":"1","policy_id":"full-history-v1"}`; unknown fields and bodies over 4096 bytes are rejected. Missing and foreign-owned sessions share a 404. The store is in memory only and is lost on restart.

提案（L4-8以降）：`POST /v1/sessions/{id}/messages`（本文は `schema_version`、`request_id`、`model_id`、`content`。新規は202とLocation）、`GET /v1/sessions/{id}/turns/{request_id}`、`POST .../cancel`、`POST .../reconcile`（暗黙の再生成なし）、`GET /v1/sessions/{id}/messages`（会話の再読込、2026-12-17に利用者が変更）、`GET .../memories`、`GET .../export`、`DELETE /v1/sessions/{id}`。呼出し側は自分で `request_id` を作って保ち、応答を失ったら同じIDと本文で再送し、409 busyでは自動再送せず、未知の状態名では送信を止める。bodyの `user_id`・`lab_id` は422で拒否し（2026-12-17、以前は「無視」）、tokenが所有者を決める。

Proposal (L4-8 onwards): `POST /v1/sessions/{id}/messages` (body `schema_version`, `request_id`, `model_id` and `content`; a new request returns 202 with Location), `GET /v1/sessions/{id}/turns/{request_id}`, `POST .../cancel`, `POST .../reconcile` (no implicit regeneration), `GET /v1/sessions/{id}/messages` (conversation reload, changed by the user on 2026-12-17), `GET .../memories`, `GET .../export` and `DELETE /v1/sessions/{id}`. A caller creates and keeps its own `request_id`, replays with the same ID and text after losing a response, never resubmits automatically on 409 busy and stops sending on an unknown state name. Any `user_id` or `lab_id` in a body is rejected with 422 (2026-12-17; previously "ignored"); the token determines ownership.

error envelope（提案）は `code`、`request_id`、`retryable`、`state` を持ち、stack traceやprompt本文を返さない。401 認証失敗、404 他所有者（存在を明かさない）、409 conflict・busy、422 不正な要求、429 上限超過（L4-11）、503 依存不可・待機上限。現行は413（4096 byte超）、405、500も返す。受理後の失敗はturnの状態で表す。

The error envelope (proposal) carries `code`, `request_id`, `retryable` and `state`, and never returns stack traces or prompt text. 401 authentication failure, 404 for others' objects without disclosing existence, 409 conflict or busy, 422 invalid request, 429 limit exceeded (L4-11), 503 dependency unavailable or waiting bound reached. The current code also returns 413 (over 4096 bytes), 405 and 500. Failures after admission are expressed as the turn's state.

2026-12-17 L4-8（assistantの提案、本人が三点を選択）：
- 利用者：会話の再読込は `GET /v1/sessions/{id}/messages`。送信の `POST .../messages` と対にし、一つのrouteは一つのことだけをする。
- 利用者：失敗理由のcodeはL4-8では扱わず、turnの状態 `failed` だけを返す。必要になった時（例えばP1の実modelでの調査）に加える。
- 利用者：4 routeはL4-8では `httptest` と合成modelだけで検証し、`main.go` にはS2-3でOllama adapterと一緒に接続する。正式なprogramに偽のmodelを入れない。
- 提案：送信は既存の `CreateTurnRequest`、本文の上限64 KiB。許可一覧にない `model_id` は422 `model_not_allowed`。新規は202とLocation `/v1/sessions/{id}/turns/{request_id}`、再送は200で現在の状態。内部は `TurnService.Submit`。照会 `GET /v1/sessions/{id}/turns/{request_id}` は状態を返し、`complete` なら回答を含む。取消 `POST /v1/sessions/{id}/turns/{request_id}/cancel` は本文なしで `executor.Cancel` を呼び、完了済みのturnには `complete` をそのまま返す。再読込は失敗・取消のuser messageも含む全messageを、各messageのturnの状態つきで返す（modelの入力とは異なる）。error envelopeは既存のsession routeも含めて `code`・`request_id`・`retryable`・`state` に揃える。404 `session_not_found`・`turn_not_found`、409 `request_conflict`・`session_busy`、422 `invalid_request`・`model_not_allowed`、413 `request_too_large`、503 `executor_full`・`executor_closed`（`retryable` はtrue、他はfalse）。実装で加えた形：本文の未知のfield（偽の `user_id`・`lab_id` を含む）は、以前の提案の「無視」ではなくsession作成と同じく422で拒否する。所有者は常にtokenで決まる。

L4-8 (the assistant's proposal; the user chose three points):
- User: conversation reload is `GET /v1/sessions/{id}/messages`, paired with the submitting `POST .../messages`, so each route does one thing.
- User: L4-8 does not add failure-reason codes and returns only the turn state `failed`. They are added when needed, for example when investigating with real models in P1.
- User: in L4-8 the four routes are verified only with `httptest` and synthetic models; they are wired into `main.go` in S2-3 together with the Ollama adapter. No fake model goes into the real program.
- Proposal: submission uses the existing `CreateTurnRequest` with a 64 KiB body limit. A `model_id` outside the allowlist gives 422 `model_not_allowed`. A new request returns 202 with Location `/v1/sessions/{id}/turns/{request_id}`; a replay returns 200 with the current state. Internally it calls `TurnService.Submit`. Lookup `GET /v1/sessions/{id}/turns/{request_id}` returns the state and, when `complete`, the answer. Cancel `POST /v1/sessions/{id}/turns/{request_id}/cancel` takes no body, calls `executor.Cancel` and returns `complete` unchanged for a finished turn. Reload returns every message, including user messages of failed and cancelled turns, each with its turn's state (unlike the model input). The error envelope, including the existing session routes, becomes `code`, `request_id`, `retryable` and `state`: 404 `session_not_found` and `turn_not_found`, 409 `request_conflict` and `session_busy`, 422 `invalid_request` and `model_not_allowed`, 413 `request_too_large`, 503 `executor_full` and `executor_closed` (`retryable` true for 503, false otherwise). Added in implementation: unknown body fields, including a forged `user_id` or `lab_id`, are rejected with 422 like session creation, rather than ignored as the earlier proposal said. The token always determines ownership.

### Ollama adapter（S2-3）

2026-12-18 利用者（assistantの提案から選択）：
- 本人が `internal/ollama` の純関数 `decodeChatResponse(body []byte, wantModel string) (Reply, error)` を書く。HTTP、期限、本文の上限、`main.go` への接続はassistant。provider型は `internal/ollama` に閉じ、`cmd/bridge` 側で `Message` と変換する。
- usage（`prompt_eval_count`・`eval_count`）が欠けても回答は保持し、`UsageKnown=false` で欠測と記録する。0とは書かない。
- `done_reason` が `length`（出力上限で切れた）でも回答は保持し、`Truncated=true` で記録する。黙って切らない。
- 要求は `stream:false`、`think:false`。思考文を生成させず、切替後の履歴にも入れない。
- 提案：壊れた応答は不正JSON・model不一致・`done` が真でない・空の回答をそれぞれ別のerrorにし、turnは `failed`。未知のfieldは無視する（Ollamaは項目を増やすため）。`UsageKnown` と `Truncated` は `GenerateResult` まで運び、turnへの保存はS5-3。

User (chosen from the assistant's proposal):
- The user writes the pure function `decodeChatResponse(body []byte, wantModel string) (Reply, error)` in `internal/ollama`. HTTP, the deadline, the body limit and wiring into `main.go` are the assistant's. Provider types stay inside `internal/ollama` and are converted to `Message` on the `cmd/bridge` side.
- When usage (`prompt_eval_count` or `eval_count`) is missing, the answer is kept and recorded as missing with `UsageKnown=false`, never as 0.
- When `done_reason` is `length` (cut by the output limit), the answer is kept and recorded with `Truncated=true`. Nothing is cut silently.
- Requests use `stream:false` and `think:false`, so no reasoning text is generated or carried into history after a switch.
- Proposal: a broken response gives a distinct error for malformed JSON, model mismatch, `done` not true and an empty answer, and the turn becomes `failed`. Unknown fields are ignored, because Ollama adds fields over time. `UsageKnown` and `Truncated` travel up to `GenerateResult`; storing them on the turn is S5-3.

<a id="memory-contract"></a>

### 記憶workerとの契約（S3-1） / Contract with the memory worker (S3-1)

2026-12-22 利用者（assistantの提案から選択）：
- 操作は `ingest`・`search`・`list`・`delete` の4つ。以前の提案の `export` と `operation-status` はservice段階で扱う。
- `ingest` は処理が終わるまで待って結果を返す。書込みの操作は `operation_id` を持ち、同じIDと同じ内容の再送は記録した結果を返し、二度書かない。
- Goとworkerは起動時に環境変数で渡す共有秘密で認証する。fileにも出力にも書かない。

提案（assistant）：
- loopbackのHTTP/JSONで、routeは `GET /health`（公開）と `POST /v1/ingest`・`/v1/search`・`/v1/list`・`/v1/delete`。scopeと検索文をURLに出さないため、読取りもPOSTにする。
- 全要求が `schema_version` と `scope`（`lab_id`・`user_id`・`session_id`）を持ち、記憶はsessionごとに分ける。記憶は `id`・`text`・`source_ids`（元のmessage ID）で返し、Mem0の型を外に出さない。
- errorは `code` と `retryable`。401 `unauthorized`、409 `operation_conflict`（同じIDで内容が違う）、413 `request_too_large`、422 `invalid_request`（未知のfieldを含む）、503 `store_unavailable`（これだけ `retryable`）。
- 記録した `operation_id` は `delete` の後も残す。遅れて届いた古い `ingest` の再送は記録した結果を返すだけで、消した記憶を戻さない。記録もmemory上にあり、workerの再起動で消える。
- S3-1のworkerはPythonの標準libraryとmemory上の仮のstoreだけで動かす。仮の検索は語の一致で、意味の近さはS3-2で扱う。Mem0・Qdrant・embedderの導入は含まない。同じfixtureをGoとPythonの両方のtestが読む。

2026-12-22, user (chosen from the assistant's proposal):
- Four operations: `ingest`, `search`, `list` and `delete`. `export` and `operation-status` from the earlier proposal move to the service phase.
- `ingest` waits until the work is finished and returns the result. Writing operations carry an `operation_id`; resending the same ID with the same content returns the recorded result and never writes twice.
- Go and the worker authenticate with a shared secret passed in environment variables at startup. It is never written to a file or to output.

Proposal (assistant):
- HTTP/JSON on loopback, with `GET /health` (public) and `POST /v1/ingest`, `/v1/search`, `/v1/list` and `/v1/delete`. Reads also use POST so that the scope and the query never appear in a URL.
- Every request carries `schema_version` and `scope` (`lab_id`, `user_id` and `session_id`), and memories are separated per session. A memory is returned as `id`, `text` and `source_ids` (the original message IDs); Mem0 types stay inside the worker.
- Errors carry `code` and `retryable`: 401 `unauthorized`, 409 `operation_conflict` (same ID, different content), 413 `request_too_large`, 422 `invalid_request` (including unknown fields) and 503 `store_unavailable`, the only retryable one.
- A recorded `operation_id` survives `delete`: a late resend of an old `ingest` only returns its recorded result and does not bring back deleted memories. The record is also in memory and is lost when the worker restarts.
- In S3-1 the worker runs on the Python standard library with a temporary in-memory store. Its search is word matching; closeness in meaning belongs to S3-2. Installing Mem0, Qdrant or an embedder is not included. The Go and Python tests read the same fixtures.

<a id="restart"></a>

### 再起動時の回復 / Recovery on restart（提案、service段階 / proposal, service phase）

model呼出しの前に `generating` を保存し、回答・usage・`answer_saved` を一つのtransactionで保存します。 / Persist `generating` before calling the model, and save the answer, usage and `answer_saved` in one transaction.

| 再起動時の記録 / Record on restart | 回復 / Recovery |
| --- | --- |
| `accepted` | 同じturnを一度だけ取得し、通常の期限・取消で続ける / Claim the turn once and continue under the normal deadline and cancellation rules |
| `generating`、保存回答なし / `generating`, no saved answer | `recovery_required` にして次の送信を保留。所有者はreconcileで「回答なしで終了」を選べ、その時だけ `failed`。遅い結果は書かせない。再試行は新しいIDで / Move to `recovery_required` and hold new sends. The owner may close it without an answer through reconcile, which alone makes it `failed`. Late results never write. A retry uses a new ID |
| `answer_saved`・`complete` | 保存回答を同じIDで返し、必要なら `complete` に進める。追加の生成は0回 / Return the saved answer under the same ID and advance to `complete` if needed, with zero extra generations |

<a id="next-model"></a>

### 次のモデルとCLI / Next model and the CLI

- 2026-11-18 利用者：同じ会話では直前のモデルを引き継ぐ。`--model` を省いた送信は、そのsessionで最後に完了した回答のモデルを使う。完了した回答がない、またはそのモデルが許可一覧にない時は送らず `--model` を求める。値は毎回serverの記録から導き、localには保存しない。研究UIも同じ規則。 / User: keep the previous model within a conversation. A send without `--model` uses the model of the session's most recent completed reply. With no completed reply, or when that model is no longer allowlisted, nothing is sent and `--model` is required. The value is derived from the server's record each time and not stored locally. The research UI follows the same rule.
- 提案（S4-1、S4-5）：stdoutは結果だけ、進捗・request ID・errorはstderr。`--json` はcommandごとに一つのJSON object。終了codeは0 成功、1 `failed`・`cancelled`、2 不正な入力、3 認証失敗・不存在、4 conflict・busy・上限、5 接続不可・503、6 未解決（中断、待機の期限切れ、`memory_pending`、`recovery_required`）、7 互換性のない応答。端末へ出す時は制御文字をescapeする。 / Proposal (S4-1, S4-5): stdout carries only results; progress, request IDs and errors go to stderr. `--json` prints one JSON object per command. Exit codes: 0 success, 1 `failed` or `cancelled`, 2 invalid input, 3 authentication failure or not found, 4 conflict, busy or limit, 5 unreachable or 503, 6 unresolved (interrupted or timed-out wait, `memory_pending`, `recovery_required`), 7 incompatible response. Control characters are escaped when writing to a terminal.
- 2026-12-21 利用者（S4-0、assistantの提案から選択）：最小CLIは独立したprogram `cmd/bridgectl` とし、処理は `internal/cli` に置く。serverとは他の人のprogramと同じくHTTPだけでつながる。受入testは `cmd/bridge` 側で実handlerと `internal/cli` をつなぐ。S4-0では `send` に毎回 `--model` を求め、省くと終了code 2。直前のモデルを引き継ぐ規則は、`MessageResponse` に `model_id` を加えたうえでS4-1で扱う。S4-0ではserverのAPIを変えない。 / User (S4-0, chosen from the assistant's proposal): the minimal CLI is a separate program, `cmd/bridgectl`, with its logic in `internal/cli`. It reaches the server only over HTTP, like other people's programs. The acceptance test in `cmd/bridge` connects the real handler to `internal/cli`. In S4-0 `send` requires `--model` every time, and omitting it gives exit code 2. The rule of keeping the previous model belongs to S4-1, after `model_id` is added to `MessageResponse`. S4-0 does not change the server API.

<a id="open-questions"></a>

### 未決事項 / Open questions

右の列は提案で、決めるのは本人です。決めたら上の該当節へ移します。 / The middle column is a proposal and the user decides. Once settled, move the item to the matching section above. L4-9〜L4-11、S2-9、S3-5、S4-3、S4-8、S7-8の行はservice段階の設計時に扱います。 / The rows for L4-9 to L4-11, S2-9, S3-5, S4-3, S4-8 and S7-8 are handled when the service phase is designed.

| 問い / Question | 提案 / Proposal | 項目 / Item |
| --- | --- | --- |
| 失敗理由の記録 / Recording failure reasons | 終端状態に固定語彙の理由codeを一つ持たせ、error envelopeの `code` と共有。2026-12-17に利用者がL4-8では扱わないと決定 / One reason code from a fixed vocabulary on terminal states, shared with the envelope's `code`. On 2026-12-17 the user decided not to handle it in L4-8 | P1以降 / P1 or later |
| 停止時のturnと期限の値 / Turns at shutdown and timeout values | 停止要求の後は受理せず、猶予を超えた生成を `failed` にする。header 5s、read 15s、write 30s、idle 60s、猶予10sの確認 / After a stop request admit nothing, and mark generation that outlasts the grace period `failed`. Confirm header 5s, read 15s, write 30s, idle 60s and a 10s grace | L4-9 |
| 呼出し側ごとの認証 / Per-caller authentication | 呼出し側ごとのtokenと `user_id`。repositoryの外のfileからhashで読む / A token and `user_id` per caller, loaded as hashes from a file outside the repository | L4-10 |
| 濫用の上限 / Abuse limits | 呼出し側ごとのtoken bucketと同時turn数、超過は429と再試行時刻 / Per-caller token bucket and concurrent-turn cap; excess returns 429 with a retry time | L4-11 |
| 保存dataの暗号化 / Encrypting stored data | まずfileの権限とbackupの置き場所、暗号化は脅威の整理の後 / File permissions and backup placement first; decide encryption after the threat model | S2-9 |
| 記憶更新が回復しないturn / A turn whose memory update never recovers | 所有者が「記憶未反映で完了」を明示し、出典に記録 / An explicit owner action to complete with memory not applied, recorded in provenance | S3-5 |
| CLIのlocal状態 / Local state of the CLI | 状態fileなし。binaryの構成は2026-12-21に決定済み（[S4-0](#next-model)） / No state file. The binary layout was settled on 2026-12-21 ([S4-0](#next-model)) | S4-1、S4-3 |
| 待機中のCtrl+C / Ctrl+C while waiting | 待機だけを止め、turnは続ける。取消は `turn cancel` / Stop waiting only and let the turn continue; cancellation is `turn cancel` | S4-3 |
| 他の機械からの到達 / Reach from other machines | loopbackのまま、SSH port forwardingで届ける / Stay on loopback and use SSH port forwarding | S4-8 |
| browserでのtokenの置き場所 / Where the browser keeps the token | memoryだけ。再認証の負担を測ってから `HttpOnly` cookieを検討 / Memory only; consider an `HttpOnly` cookie after measuring the reauthentication burden | S7-8 |
| 統計と採点者 / Statistics and raters | caseごとのpaired bootstrapの区間と二重採点部分のCohen's κ。90%は各方式に別々に適用 / Case-level paired bootstrap intervals and Cohen's κ on the double-scored subset; apply 90% to each policy separately | S6-2 |
| 評価の規模 / Size of the evaluation | 出発案（324 run）をpilotの実測と月30時間から見直す。二重採点は一部だけ / Revisit the starting proposal (324 runs) against the pilot and the 30 hours a month; double-score only a subset | S6-2 |
| 配備先の機械 / Deployment machines | service段階の設計時に確認 / Confirm when the service phase is designed | service段階 / Service phase |

<a id="done"></a>

## 完了記録 / Done log

詳しい証拠（基点commit、実行command、test数）は `git show 1b5dc52:PLAN.md` にあります。 / Detailed evidence (base commits, commands and test counts) is in `git show 1b5dc52:PLAN.md`.

| 日付 / Date | 完了 / Done | commit |
| --- | --- | --- |
| 2026-12-22 | S3-1：Goと記憶workerの契約。本人が操作の範囲・待ち方・認証を決め（[決定記録](#memory-contract)）、assistantが [worker](worker/memory_worker.py)、[Go client](internal/memory/client.go)、[共有fixture](contracts/memory-v1.json) 34 stepとtestを書いた。Python側は全step、Go側は19 stepを偽serverと実際のworkerの両方で確認。一時copyで各側のfield名をわざと変えると、その側のtestが失敗することも確認した。本人の予測：同じ `operation_id` で内容が違えば拒否する。本人の回答（最初は「不清楚」、例による再説明の後、片側だけ変えた時を問われて）：「Go 的测试马上失败」。storeはmemory上の仮のもので、起動するserverには未接続 / S3-1: the contract between Go and the memory worker. The user decided the operations, the waiting style and authentication (see the [decision log](#memory-contract)), and the assistant wrote the [worker](worker/memory_worker.py), the [Go client](internal/memory/client.go), the 34-step [shared fixtures](contracts/memory-v1.json) and the tests. The Python side checks every step; the Go side checks 19 steps against both a fake server and the real worker. In a temporary copy, deliberately changing a field name on each side made that side's tests fail. The user's prediction: refuse the same `operation_id` with different content. The user's answer (first "not clear"; after another explanation with an example, asked what happens when only one side changes): "Go's tests fail immediately". The store is temporary and in memory, and nothing is wired into the running server | この行と同じcommit / Same commit as this row |
| 2026-12-22 | P1：許可済みの二つのmodelで、HTTP経由の同じ会話のA → B → Aが玄界で通った。原型の完成。assistantが [実行script](scripts/genkai/p1_aba.py) と [job](scripts/genkai/p1_aba.sh) を書き、この回は本人の指示でassistantが玄界へ提出した。`761e999` からbuildしたbridgeとbridgectl、Ollama v0.40.25、Model A `qwen3.8:27b-q4_K_M`、Model B `gemma4:31b-it-q4_K_M`、context 8192、GPU 1枚。各turnでmodelが読んだmessageは1・3・5件で、それまでの会話と完全に一致した（bridgeとOllamaの間の記録による）。観測（一回）：最後の回答は「November 15」。読込み後の各turnは0.5〜1.0秒、GPU memoryは40,567 MiB、jobは90秒。訂正が続くかの評価ではない。記録のJSONLはrepositoryに入れていない / P1: with the two authorized models, A → B → A in one conversation over HTTP passed on Genkai. This completes the prototype. The assistant wrote the [runner](scripts/genkai/p1_aba.py) and the [job](scripts/genkai/p1_aba.sh), and submitted this run on Genkai at the user's instruction. It used bridge and bridgectl built from `761e999`, Ollama v0.40.25, Model A `qwen3.8:27b-q4_K_M`, Model B `gemma4:31b-it-q4_K_M`, context 8192 and one GPU. The models read 1, 3 and 5 messages in the three turns, exactly the conversation so far, as recorded between the bridge and Ollama. Observed once: the last reply was "November 15", each turn took 0.5 to 1.0 seconds after loading, GPU memory was 40,567 MiB and the job took 90 seconds. This is not an evaluation of whether corrections persist. The JSONL record is not in the repository | `74eb08b` |
| 2026-12-22 | S4-0：他の人のprogramと同じHTTPの入口から会話できる。assistantが `internal/cli`、`cmd/bridgectl` とtestを書いた。実handlerと合成modelで、CLI経由のA → B → A、終了code、tokenが引数にも出力にも現れないことを確認（[cli_acceptance_test.go](cmd/bridge/cli_acceptance_test.go)）。本人の予測：「受理後に待機中の接続が切れたら終了code 6」。本人の復述（新しい番号で送り直すとどうなるかへの答え）：「会多出一条重复提问」（重複した質問が一つ増える） / S4-0: you can hold the conversation through the same HTTP entry other programs use. The assistant wrote `internal/cli`, `cmd/bridgectl` and the tests. Against the real handler with synthetic models they confirm A → B → A through the CLI, the exit codes, and that the token appears in neither arguments nor output. The user's prediction: "exit code 6 when the connection drops while waiting after acceptance". The user's restatement, answering what happens when resending under a new ID: "会多出一条重复提问" (one duplicate question is added) | `22f0fe0` |
| 2026-12-22 | S2-3：壊れた応答は理由ごとのerrorにし、欠けたusageと切れた回答は印を付けて保持する。本人がassistantの段階的なhint（一部は穴埋めのcode）を使って `decodeChatResponse`（[decode.go](internal/ollama/decode.go)）を書き、assistantがreviewした。assistantがHTTP client、`main.go` への接続、testを書いた。Windows Go 1.26.0で `go vet ./...` と `go test -race ./... -count=1` 成功。smoke（一回の観測）：本人のPCのOllama 0.40.25と `qwen3:8b`（Q4_K_M、digest `500a1f067a9f`）で、実server・実CLI経由の3 turnが完了し、12日から15日への訂正の後に「November 15.」と答えた。所要は初回87.8秒、以後は各0.6秒。modelは一つだけで、切替の検証ではない。L4-8以来の古いerror形式を期待して失敗していた起動testも直した（mainのCIは2026-12-18から失敗） / S2-3: each kind of broken response gives its own error, while missing usage and a cut answer are kept and marked. The user wrote `decodeChatResponse` ([decode.go](internal/ollama/decode.go)) using the assistant's stepwise hints, partly fill-in-the-blank code, and the assistant reviewed it. The assistant wrote the HTTP client, the wiring into `main.go` and the tests. `go vet ./...` and `go test -race ./... -count=1` passed on Windows Go 1.26.0. Smoke (a single observation): with Ollama 0.40.25 and `qwen3:8b` (Q4_K_M, digest `500a1f067a9f`) on the user's PC, three turns completed through the real server and CLI, and after the correction from the 12th to the 15th it answered "November 15." The first turn took 87.8 seconds and the later ones 0.6 seconds each. Only one model was used, so this does not verify switching. The startup test, which still expected the error format from before L4-8, was also fixed (CI on main had failed since 2026-12-18) | `ed8ca9c` |
| 2026-12-18 | L4-8：応答が届かなかった利用者は、番号で照会するか同じ要求を再送して結果を知る。assistantが4 route（送信 `POST /v1/sessions/{id}/messages`、照会 `GET .../turns/{request_id}`、取消 `POST .../turns/{request_id}/cancel`、再読込 `GET .../messages`）、`TurnService` の `Lookup`・`Cancel`・`Conversation`、全routeで共通のerror envelopeを [turn_http.go](cmd/bridge/turn_http.go) などに書いた。test（assistant作成）は [turn_http_test.go](cmd/bridge/turn_http_test.go) の12件で、合成modelによるHTTP経由のA → B → A、応答を失った後の照会と再送（modelの呼出しは1回）、busy・conflict・待機上限・停止、他所有者は4 routeすべて404を確認。基点 `e8e4aa4`、Windows Go 1.26.0で `gofmt -l .` が空、`go vet ./...` と `go test -race ./... -count=3` 成功。`main.go` への接続はS2-3。審読（具体例と比喩による説明、二回）。本人の復述：一回目「凭号查询或原样重发」（番号で照会するか同じ要求をそのまま再送する）、二回目「人看到全部消息」（人は全messageを見る。modelは完了した問答の対と今回の発言だけを読む） / L4-8: a user who lost the response learns the outcome by looking it up by its number or resending the same request. The assistant wrote the four routes (submit `POST /v1/sessions/{id}/messages`, lookup `GET .../turns/{request_id}`, cancel `POST .../turns/{request_id}/cancel`, reload `GET .../messages`), `TurnService.Lookup`, `Cancel` and `Conversation`, and one error envelope for every route, in [turn_http.go](cmd/bridge/turn_http.go) and related files. The 12 tests (assistant-written) in [turn_http_test.go](cmd/bridge/turn_http_test.go) cover A → B → A over HTTP with synthetic models, lookup and replay after a lost response (the model is called once), busy, conflict, the waiting limit and shutdown, and 404 for other owners on all four routes. On base `e8e4aa4` with Windows Go 1.26.0, `gofmt -l .` was empty and `go vet ./...` and `go test -race ./... -count=3` passed. Wiring into `main.go` is S2-3. Reviewed in two walkthroughs with a concrete example and an analogy. The user's restatements: first, "look it up by its number, or resend the same request unchanged"; second, "people see every message" (the model reads only completed pairs and the current message) | `e21e88a`、本commit / This commit |
| 2026-12-17 | Sprint 1のreview：`97f604e` で期限・取消・遅れた回答・切替後の履歴の主要test 21件を `go test -race -count=1 -v` で実演し、すべて成功 / Sprint 1 review: on `97f604e`, 21 key tests for deadlines, cancellation, late answers and history after switching were demonstrated with `go test -race -count=1 -v`, all passing | `97f604e` |
| 2026-12-15 | L4-7：Aに戻った時、Aは完了済みの問答の対と今回の発言だけを読む。本人が純関数 `buildHistory`（[history.go](cmd/bridge/history.go)）を書き、assistantがreviewして受け入れた。assistantが `Message.RequestID` の記入、`StartGenerating` からの呼び出し、`ownedSession` と `TurnService`（[turn_service.go](cmd/bridge/turn_service.go)）を書き、状態図に `accepted → failed` を加えた。test（assistant作成）は [history_test.go](cmd/bridge/history_test.go)、[turn_service_test.go](cmd/bridge/turn_service_test.go)、[executor_history_test.go](cmd/bridge/executor_history_test.go)。基点 `086054d`、Windows Go 1.26.0で `go vet ./...` と `go test -race ./... -count=3` 成功。審読：本人の希望で、三問の代わりにassistantがstore側と `TurnService` を一行ずつ説明し、本人が一文で復述した。問「受理後に `executor.Submit` が失敗して `FailTurn` を呼ばなければ何が起きるか」への本人の答え：「用户就发不了消息了」（利用者はもうmessageを送れなくなる）。`TurnService` はまだHTTPに接続していない / L4-7: when you switch back to A, A reads only completed question-and-answer pairs plus the current message. The user wrote the pure function `buildHistory` ([history.go](cmd/bridge/history.go)); the assistant reviewed and accepted it. The assistant wrote the `Message.RequestID` plumbing, the call from `StartGenerating`, and `ownedSession` and `TurnService` ([turn_service.go](cmd/bridge/turn_service.go)), and added `accepted → failed` to the state diagram. Tests (assistant-written) are [history_test.go](cmd/bridge/history_test.go), [turn_service_test.go](cmd/bridge/turn_service_test.go) and [executor_history_test.go](cmd/bridge/executor_history_test.go). On base `086054d` with Windows Go 1.26.0, `go vet ./...` and `go test -race ./... -count=3` passed. Review: at the user's request, instead of three questions the assistant walked through the store side and `TurnService` line by line and the user restated the point in one sentence. Asked what happens if `executor.Submit` fails after admission and `FailTurn` is not called, the user answered: the user can no longer send messages. `TurnService` is not yet wired to HTTP | 本commit / This commit |
| 2026-12-10 | L4-6：生成期限、明示取消、遅れた回答の拒否。本人がassistantの参考codeを7つの小さな手順で打ち込み、各手順を `go build ./...` で確認。test（assistant作成、2026-12-08）は [turn_deadline_store_test.go](cmd/bridge/turn_deadline_store_test.go) と [executor_deadline_test.go](cmd/bridge/executor_deadline_test.go)。基点 `6d1ca97`、Windows Go 1.26.0で `go vet ./...` と `go test -race ./... -count=5` 成功。同時の確定と取消の競合は50回中、遅れた回答で `failed` 28・`cancelled` 22、間に合った回答で `complete` 20・`cancelled` 30（一回の観測）。L4-5の三問の自由記述は同日に完了 / L4-6: generation deadline, explicit cancellation and refusal of late answers. The user typed the assistant's reference code in seven small steps, checking each with `go build ./...`. Tests (assistant-written, 2026-12-08) are [turn_deadline_store_test.go](cmd/bridge/turn_deadline_store_test.go) and [executor_deadline_test.go](cmd/bridge/executor_deadline_test.go). On base `6d1ca97` with Windows Go 1.26.0, `go vet ./...` and `go test -race ./... -count=5` passed. In 50 rounds of concurrent commit and cancel, a late answer gave `failed` 28 and `cancelled` 22, and a timely answer gave `complete` 20 and `cancelled` 30 (one observation). The free-form explanation of the three L4-5 questions was completed the same day | `523cca8` |
| 2026-12-02 | L4-5：待機上限付きexecutorとmemory上のA → B → A。`go test -race -count=5` 成功 / L4-5: bounded executor and in-memory A → B → A; `go test -race -count=5` passed | `1b5dc52` |
| 2026-12-02 | L4-4：32件同時要求の原子的な受理。`go test -race -count=3` 成功 / L4-4: atomic admission of 32 concurrent requests; `go test -race -count=3` passed | `6c59755` |
| 2026-11-20 | L4-3：`Turn` 値と再送判定 / L4-3: the `Turn` value and replay check | `a40978e` |
| 2026-11-19 | L4-1、L4-2：8状態と遷移表。L4-9前半：serverの期限と停止（assistant作成、値は本人の確認待ち） / L4-1 and L4-2: eight states and the transition table. First half of L4-9: server timeouts and shutdown (assistant-written; values await the user's confirmation) | `bd2db93` |
| 2026-11-18 | CIに `go vet`、race detector、起動testを追加（Go 1.25.xと1.26.x） / CI gained `go vet`, the race detector and the startup test (Go 1.25.x and 1.26.x) | `c1626b6` |
| 2026-11-12〜13 | L3：Bearer認証、session API、許可model一覧、環境設定からの起動 / L3: Bearer authentication, the session API, the model allowlist and environment-based startup | `4f341b0` |
| 2026-11-12 | 日英の公開websiteをmainとGitHub Pagesに公開 / Published the Japanese and English website to main and GitHub Pages | `eee6aca` |
| 2026-11-10 | L1、L2：Session、所有者、Message検証、`CreateTurnRequest`、`ModelClient` / L1 and L2: Session, ownership, Message validation, `CreateTurnRequest` and `ModelClient` | `cc7fe99` |

<a id="gates"></a>

## 評価と実行のゲート / Evaluation and execution gates

比較する3方式は全履歴、逐次要約、Mem0です。出発案は開発12・最終36 case、3方式 × 3反復、24 turn・6 probe、324 conversation runです。品質90%以上、全履歴比で5 percentage point以内の低下、回答入力token 30%以上の削減は、評価前に固定する目標案です。公開benchmarkを本projectの結果としません。

The three policies are full history, rolling summary and Mem0. The starting proposal is 12 development and 36 final cases, three policies × three repetitions, 24 turns with six probes, and 324 conversation runs. Quality of at least 90%, degradation within 5 percentage points of full history and at least 30% fewer answer-input tokens are proposed targets to freeze before evaluation. Published benchmarks are never presented as project results.

依存導入、大型modelの取得、有料API、遠隔実行は本人の事前許可が必要です。玄界ではaccount、GPU基盤のOSS適用範囲、配布物、実行権限を確認してからjobを扱います。初期の上限は1 GPU、smoke 30分、開発pilot 60分で、全評価枠はpilotの実測から決めます。 実modelの測定はすべて玄界で行い、assistantがjob scriptを書いて本人が実行します（2026-12-12）。

Installing dependencies, downloading large models, paid APIs and remote execution need the user's prior authorization. On Genkai, verify the account, the GPU platform's OSS boundary, artifacts and execution authorization before running jobs. Initial caps are one GPU, 30 minutes for smoke and 60 minutes for a development pilot. The full allocation is sized from the pilot. Every measurement with real models runs on Genkai; the assistant writes the job scripts and the user runs them (2026-12-12).
