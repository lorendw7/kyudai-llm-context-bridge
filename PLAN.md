# 作業計画 / Plan

更新 / Updated: 2026-12-10 (Asia/Tokyo)

本書は唯一の作業一覧で、決定記録も兼ねます。進め方、現在のSprint、Product backlog、決定記録、完了記録、評価のゲートをここに置きます。

This file is the sole action list and also the decision log. It holds the way of working, the current sprint, the product backlog, decisions, the done log and the evaluation gates.

2026-12-09に利用者の依頼で文書を整理し、1週間のSprintで進める敏捷開発に切り替えました。`docs/`、`CONTRIBUTING.md`、`SECURITY.md` を削除し、今も有効な決定は[決定記録](#decisions)へ、安全の方針は[README](README.md#security)へ移しました。旧文書と過去の受入記録の全文は削除前のcommit `1b5dc52` に残ります（例：`git show 1b5dc52:docs/contracts.md`）。

On 2026-12-09, at the user's request, the documentation was consolidated and work switched to agile development in one-week sprints. `docs/`, `CONTRIBUTING.md` and `SECURITY.md` were deleted. Decisions still in force moved to the [decision log](#decisions) and the security policy to the [README](README.md#security). The full old documents and acceptance records remain at commit `1b5dc52`, before the deletion (for example `git show 1b5dc52:docs/contracts.md`).

<a id="how-we-work"></a>

## 進め方 / How we work

| 要素 / Element | 内容 / Practice |
| --- | --- |
| Sprint | 1週間、水曜から火曜まで。Sprint 1は2026-12-09〜12-15 / One week, Wednesday to Tuesday. Sprint 1 runs 2026-12-09 to 12-15 |
| 計画 / Planning | Sprintの始めに本人が目標を一つ決め、backlogの上から項目を取る。型とmethodの形を実装前に合意し、assistantがそれに合わせてtestを書く / At the start the user sets one sprint goal and pulls items from the top of the backlog. Types and method shapes are agreed before implementation, and the assistant writes tests against them |
| 進行中の上限 / WIP limit | 本人の核心項目は同時に一つ / One core item of the user's in progress at a time |
| 毎回の作業 / Each session | 2026-12-09に利用者が簡素化。①②assistantが参考codeを会話内で一段ずつ示し、基礎知識はそのcodeの各行に沿って説明する（2026-12-10、抽象的な説明を先に置かない）。③本人が自分でfileに打ち込む。④testを実行し、失敗はassistantが説明して本人が直す。一回の説明は小さな手順一つだけで、各手順を `go build ./...` などで確かめ、本人の合図で次へ進む / Simplified by the user on 2026-12-09. (1)(2) The assistant shows reference code in chat, one part at a time, and explains the fundamentals through each line of that code (2026-12-10: no abstract explanation up front). (3) The user types it into the files. (4) Run the tests; the assistant explains failures and the user fixes them. Each message teaches one small step, checked with `go build ./...` or similar, and the next step starts on the user's signal |
| Review | Sprintの終わりに動く増分をcommandで実演し、[完了記録](#done)に一行で残す / At sprint end, demonstrate the working increment with commands and record it in one line in the [done log](#done) |
| 振り返り / Retrospective | 続ける・変える・試すを各一行、[現在のSprint](#sprint)に書く / One line each for keep, change and try, written in the [current sprint](#sprint) |
| Backlogの整理 / Refinement | assistantが分割と順序を提案し、本人が順序を決める。新しい要求はまずbacklogに入れる / The assistant proposes splits and order, and the user decides the order. New requests enter the backlog first |

担当は[協働規則](AGENTS.md)に従います。初めて出る型や概念は本人が書き、assistantは本人が一度書いた型の繰り返し、test、fixture、test-only fake、文書、公開websiteを書きます。backlogの「成果物と担当」列が各項目の担当で、本人はいつでも変更できます。

Authorship follows the [collaboration guidelines](AGENTS.md). The user writes the first instance of every pattern and concept. The assistant writes repetitions of a pattern the user has already written once, tests, fixtures, test-only fakes, documents and the public website. The "deliverable and author" column names the author of each item, and the user may change it at any time.

<a id="dod"></a>

### 完了の定義 / Definition of done

項目は次をすべて満たした時に完了です。 / An item is done when all of the following hold.

1. 完了条件をtestまたは実演で確かめた。実行していないcheckを成功と書かない。 / Its done-when criteria are confirmed by tests or a demonstration. An unexecuted check is never recorded as passed.
2. `gofmt -l .` が空で、`go vet ./...` と `go test -race ./... -count=1` が成功する。CIでも同じ。 / `gofmt -l .` is empty and `go vet ./...` and `go test -race ./... -count=1` pass, locally and in CI.
3. 本人が参考codeを自分で打ち込み、分からない行をその場で質問した。 / The user typed the reference code personally and asked about any unclear line on the spot.
4. 新しい決定を[決定記録](#decisions)に、完了を[完了記録](#done)に日英で書いた。 / New decisions are in the [decision log](#decisions) and the completion in the [done log](#done), in Japanese and English.
5. 合成dataだけを使い、秘密・実会話・model weights・DBをcommitしていない。 / Only synthetic data is used, and no secrets, real conversations, model weights or databases are committed.

Epic（S1〜S7）は、各表の下の「Epicの受入」を満たした時に完了です。 / An epic (S1–S7) is done when the epic acceptance under its table holds.

<a id="sprint"></a>

## 現在のSprint / Current sprint

**Sprint 1（2026-12-09〜12-15） / Sprint 1 (2026-12-09 to 12-15)**

目標（assistantの提案、本人が確定）：遅れた回答と取消があっても状態が壊れないexecutorを完成させる。

Goal (the assistant's proposal, for the user to confirm): finish an executor whose state stays correct under late answers and cancellation.

| 項目 / Item | 状態 / Status |
| --- | --- |
| L4-6 本人の実装 / The user's implementation | 2026-12-10完了。[完了記録](#done)を参照 / Done on 2026-12-10; see the [done log](#done) |
| L4-5の三問を自由記述で説明 / Free-form explanation of the three L4-5 questions | 未実施。goroutineを止める者、model呼出し中にlockを持たない理由、`Close` がlockを外してから待つ理由 / Not done. Who stops the goroutine, why the lock is not held during the model call, and why `Close` unlocks before waiting |
| L4-7（余裕があれば） / L4-7 (stretch) | 未着手 / Not started |

振り返り：Sprintの終わりに記入します。 / Retrospective: filled in at sprint end.

<a id="backlog"></a>

## Product backlog

製品目標：同じ会話の中でlocalのOSS modelを切り替えても文脈と記憶が続くことをCLIとAPIで検証し、玄界で評価して日英で報告する。研究UIは検証の後に加える。

Product goal: verify through the CLI and API that context and memory carry over when switching local OSS models within one conversation, then evaluate on Genkai and report in Japanese and English. The research UI is added after verification.

上から順に取ります。IDは過去の記録とtestの注記に合わせて変えません。全ての項目で、[締切を12日から15日に訂正する合成会話](website/index.html#handoff)を使います。最終評価には独立したcaseを使います。

Pull from the top. IDs stay unchanged to match past records and test comments. Every item uses the [synthetic conversation that corrects a deadline from the 12th to the 15th](website/index.html#handoff). Final evaluation uses independent cases.

<a id="s1"></a>

### S1 合成モデルで切替 / Switching with synthetic models

依存追加なし。すべて `cmd/bridge` 内で書きます。L1–L3とL4-1〜L4-6は[完了](#done)。 / No new dependencies; everything stays in `cmd/bridge`. L1–L3 and L4-1 to L4-6 are [done](#done).

| ID | 問い / Question | 成果物と担当 / Deliverable and author | 完了条件 / Done when |
| --- | --- | --- | --- |
| L4-7 | Aに戻った時、Aは何を読むか。 / What does A read when you switch back? | 本人 / User · 完了済みの対と今回の発言を並べる履歴組立、所有者確認を含むturnのuse case / History assembly of completed pairs plus the current message, and a turn use case that checks ownership | 最後の入力が `[user1,answer1,user2,answer2,user3]` と完全一致。失敗・取消の発言と別sessionの目印は含まれない / The final input equals exactly those five IDs. Failed or cancelled messages and a marker from another session are absent |
| L4-8 | 応答が届かなかった利用者はどう結果を知るか。 / How does a user who lost the response learn the outcome? | 共同 / Shared · 本人が送信routeのhandler、DTOとdomain値の変換、error envelopeを書く。assistantは同じ型の残り3 route（照会・取消・会話再読込）とtestを書く / The user writes the submit handler, DTO-to-domain mapping and the error envelope. The assistant writes the remaining three routes of the same shape (lookup, cancel, conversation reload) and the tests | HTTP経由のA → B → A、再送・競合・busy、切断後の続行、他所有者は404。S1の機能受入 / A → B → A over HTTP, replay, conflict and busy, continuation after disconnect and 404 for other owners. This is the functional acceptance of S1 |
| L4-9 | 停止を頼まれた時、進行中の回答はどうなるか。 / What happens to in-flight replies on shutdown? | 本人 / User · 停止時に新規受理を止めて進行中turnを終端にする処理。前半のassistant版 `server.go` を見ずに、同じ `server_test.go` を通す期限・停止処理を自分で書き、差を比べて本人の版を採用する / Stopping admission and settling active turns at shutdown. Without looking at the assistant's earlier `server.go`, write timeouts and shutdown that pass the same `server_test.go`, compare the two and adopt the user's version | 停止要求後は新規受理を拒否し、進行中turnが終端状態になる。CIのvet・race・起動testが成功 / After a stop request, admission is refused and active turns reach a terminal state. Vet, race and the startup test pass in CI |
| L4-10 | tokenを一文字ずつ当てられるか。 / Can a token be guessed one character at a time? | 共同 / Shared · 本人が脅威の一覧と優先度を決め、呼出し側ごとのtoken認証を書く。assistantが脅威の一覧を[決定記録](#decisions)に、読んだ参考資料の版と参照日を[技術構成](#stack)の表に記録する / The user decides the threat list and priorities and writes per-caller token authentication. The assistant records the threats in the [decision log](#decisions) and the edition and access date of each reference read in the [technology stack](#stack) table | 二つのtokenの会話が互いに404。失効したtokenは401。設定fileとlogに平文のtokenがない。比較が定数時間の関数を通る / Conversations under two tokens are 404 to each other. A revoked token gets 401. No plaintext token appears in the config file or logs. Comparison goes through a constant-time function |
| L4-11 | 一人のprogramが全員の枠を使い切らないか。 / Can one program use up everyone's capacity? | 本人 / User · rate limitと監査logのmiddleware、認証を含む重ねる順序の決定。assistantはtestだけを書く / The rate-limit and audit-log middleware, and the decision on chaining order including authentication. The assistant writes only the tests | 上限超過は429で、他の呼出し側は影響を受けない。監査logに誰が・何を・結果があり、tokenと本文がない。改行を含む入力でlogの行が増えない。順序を入れ替えると失敗するtestがある。S1の受入 / Excess gets 429 while other callers are unaffected. The audit log has who, what and outcome, with no token or message text. Input containing line breaks adds no log lines. A test fails when the chain order is swapped. This accepts S1 |

**Epicの受入 / Epic acceptance:** 同一sessionのfake A → B → A、履歴の順序、重複・競合、期限・取消・切断・遅延結果、他所有者の拒否、呼出し側ごとのtokenでの隔離、上限超過の拒否、logに秘密がないこと。 / Fake A → B → A in one session, history order, replay and conflict, deadline, cancellation, disconnect and late results, denial across owners, isolation by per-caller tokens, refusal beyond limits and no secrets in logs.

### S2 実モデルと正本保存 / Real models and authoritative storage

| ID | 問い / Question | 成果物と担当 / Deliverable and author | 完了条件 / Done when |
| --- | --- | --- | --- |
| S2-1 | この依存を入れると何が一緒に入るか。 / What else arrives with this dependency? | 共同 / Shared · 本人がSQLite driver、Ollama、使用modelを選び、導入を許可する。assistantが技術構成の表に記録する / The user selects the SQLite driver, Ollama and models and approves installation. The assistant records them | [技術構成](#stack)の表にversion・license・hash・参照日を記録 / Version, license, hash and access date recorded in the [technology stack](#stack) table |
| S2-2 | 同じ文は何tokenになるか。 / How many tokens is this sentence? | 本人 / User · 許可後、合成文での予測と `prompt_eval_count` の観測記録 / After authorization, predictions and observed `prompt_eval_count` for synthetic text | 予測と観測の差を説明でき、model digestと設定を記録 / The gap between prediction and observation is explained, with model digest and settings recorded |
| S2-3 | 相手の応答が壊れていたら何を返すか。 / What do you return when the provider's response is broken? | 本人 / User · `ModelClient` を実装するOllama adapter。最初のpackage抽出 / An Ollama adapter implementing `ModelClient`, the first package extraction | fake serverでtimeout・不正JSON・usage欠測・model不一致を検証。許可済みmodelでA → B → Aのsmoke / A fake server verifies timeout, malformed JSON, missing usage and model mismatch. A → B → A smoke with authorized models |
| S2-4 | 履歴が入り切らない時、黙って切ってよいか。 / May history be cut silently when it does not fit? | 本人 / User · 送信前の予算検査 / A preflight budget check | 超過は明示的な失敗になり、事前の数とruntimeの数の差を記録 / Overflow is an explicit failure, and preflight versus runtime counts are recorded |
| S2-5 | 二つ目のactive turnを誰が止めるか。 / Who stops a second active turn? | 本人 / User · schemaと最初のmigration / The schema and first migration | 一時DBで、重複request ID・二つ目のactive turn・不正な状態値を制約が拒否 / On a temporary database, constraints reject a duplicate request ID, a second active turn and an invalid state |
| S2-6 | 途中で落ちたら何が残るか。 / What remains after a failure midway? | 本人 / User · L4-4と同じ原子操作を持つSQLite repository / A SQLite repository offering the same atomic operations as L4-4 | 同じ契約testがmemory版とSQLite版の両方で成功 / One contract suite passes against both the memory and SQLite implementations |
| S2-7 | 再起動後、この回答をもう一度生成してよいか。 / After a restart, may this reply be generated again? | 本人 / User · [再起動時の判定](#restart)どおりの起動時照合 / Startup reconciliation following the [restart decisions](#restart) | 各切断点でprocessを止め、表どおりに回復。保存回答は同じIDで返り、追加生成0回 / Stop the process at each cut point and recover as tabled. The saved reply returns under the same ID with zero extra generations |
| S2-8 | 古いDBを新しいbinaryで開けるか。 / Can a new binary open an old database? | 本人 / User · migrationを順に適用して版を記録する実行処理と、実際に必要になった変更のmigration。assistantはbackup手順の文書とtestを書く / The runner that applies migrations in order and records the version, plus the migration for a change that is actually needed. The assistant writes the backup procedure and tests | 旧版DBの複製を移行し、backupから復元して整合検査が成功。S2の機能受入 / Migrate a copy of the old database, restore from backup and pass the integrity check. This is the functional acceptance of S2 |
| S2-9 | DBのfileを他の人が開けたら、何が読めるか。 / What can someone read if they open the database file? | 本人 / User · 保存fileの権限設定と起動時の検査、暗号化するかどうかの決定 / Permission settings for stored files with a startup check, and the decision on encryption | Linuxでは権限が広すぎるDB fileで起動を拒否し、backupとexportも同じ権限で作られる。Windowsでは置き場所を利用者のprofile内に限る。Ollamaがloopbackだけで待ち受けることを確認。S2の受入 / On Linux, startup is refused for an over-permissive database file, and backups and exports are created with the same permissions. On Windows, storage is confined to the user's profile. Ollama is confirmed to listen on loopback only. This accepts S2 |

**Epicの受入 / Epic acceptance:** 許可済みmodelで切替、usageと予算超過を確認。再起動後に保存回答を同じIDで取得し、再送で生成を重ねない。 / Switch with authorized models and verify usage and budget overflow. After a restart, retrieve the saved reply by its ID and replay without another generation.

### S3 記憶と3方式の比較 / Memory and three policies

| ID | 問い / Question | 成果物と担当 / Deliverable and author | 完了条件 / Done when |
| --- | --- | --- | --- |
| S3-1 | 二つのprocessはどう約束を共有するか。 / How do two processes share a contract? | 共同 / Shared · 本人が契約を決め、一つの操作（ingest）をPythonのhandlerからGoのclientまで通して書く。assistantは同じ型の残りの操作とfixtureを書く / The user decides the contract and writes one operation (ingest) end to end, from the Python handler to the Go client. The assistant writes the remaining operations of the same shape and the fixtures | 同じ契約fixtureをGo側とworker側の両方で検証 / The same contract fixtures verified on both the Go and worker sides |
| S3-2 | 「意味が近い」をどう計算するか。 / How is "similar in meaning" computed? | 本人 / User · 固定embedderでのingestとsearch / Ingest and search with a pinned embedder | 合成の事実を検索でき、別scopeの記憶は0件 / Synthetic facts are retrieved, and other scopes return nothing |
| S3-3 | Mem0は訂正をどう扱うか。 / How does Mem0 treat a correction? | 本人 / User · Mem0経由のingestと出典mapping / Ingest through Mem0 with source mapping | 12日から15日への訂正後、有効な記憶は1件で出典は `user2` / After correcting the 12th to the 15th, one current memory remains with source `user2` |
| S3-4 | 要約を要約し続けると何が失われるか。 / What is lost when summaries are summarized again? | 本人 / User · 逐次要約と、3方式を切り替えるcontext policy / Rolling summary and a context policy selecting among three implementations | 同じcase・予算で3方式が動き、選んだsourceと省略を記録 / All three run on the same case and budget, recording selected sources and omissions |
| S3-5 | 回答は保存できたが記憶更新が失敗した。 / The answer is saved but the memory update failed. | 本人 / User · `memory_pending` の処理、照合、所有者による終了 / Handling of `memory_pending`, reconciliation and owner-initiated closure | 更新失敗後に回復し、追加生成0回。回復中は次の要求がbusy / Recovery after a failed update with zero extra generations. New requests are busy during recovery |
| S3-6 | 他人の記憶IDを直接指定されたら。 / What if someone supplies another user's memory ID? | 本人 / User · Goとworkerの両方でのscope検証 / Scope validation in both Go and the worker | 他user・lab・sessionの検索と直接指定が全て拒否 / Search and direct access across users, labs and sessions are all denied |
| S3-7 | 削除の後に届いた書込みをどう止めるか。 / How do you stop a write arriving after deletion? | 本人 / User · session全体のexportと削除 / Session-wide export and deletion | 全storeで削除を確認し、遅延writeを拒否。更新待ち中のexportは409 / Deletion confirmed in every store, late writes rejected and export during pending work returns 409 |
| S3-8 | 外部に何も送っていないとどう示すか。 / How do you show nothing leaves the machine? | 本人 / User · 外向き通信を遮断した実行手順 / A run procedure with outbound traffic blocked | 遮断下で訂正・隔離・削除の検証が成功。S3の機能受入 / Correction, isolation and deletion checks pass with traffic blocked. This is the functional acceptance of S3 |
| S3-9 | 記憶の中に「前の指示を無視せよ」と書かれていたら。 / What if a memory says "ignore the previous instructions"? | 本人 / User · 記憶と履歴をdataとして区切って渡すcontext組立と、注入を含む合成case / Context assembly that passes memory and history as delimited data, plus synthetic cases containing injections | 注入を含む合成caseで、他scopeの記憶が入力に現れず、回答がそのまま権限のある操作にならない。モデルが注入に従った回数は結果として記録し、防げたとは主張しない。S3の受入 / With synthetic injection cases, no other scope's memory appears in the input and a reply never becomes a privileged action. How often the model obeyed the injection is recorded as a result, with no claim that it was prevented. This accepts S3 |

**Epicの受入 / Epic acceptance:** 同じcase・予算で3方式とoverflowを確認。外向き通信を遮断して訂正・隔離・削除を確かめ、回答保存後の回復と削除後の遅延writeの拒否を確認。 / Check the three policies and overflow with the same case and budget. With outbound traffic blocked, verify corrections, isolation and deletion, recovery after the answer is saved, and rejection of late writes after deletion.

### S4 CLIと他のprogramからの利用 / CLI and use from other programs

| ID | 問い / Question | 成果物と担当 / Deliverable and author | 完了条件 / Done when |
| --- | --- | --- | --- |
| S4-1 | commandが失敗した時、呼び出したscriptにどう伝わるか。 / How does a failed command tell the script that called it? | 共同 / Shared · 本人がbinary構成と終了codeを決め、`run` 関数、最初のsubcommand `models`、`internal/client` の最初の呼出しを書く。assistantは同じ型の `session create/list/show` とtestを書く / The user decides the binary layout and exit codes and writes the `run` function, the first subcommand `models` and the first call in `internal/client`. The assistant writes `session create/list/show` in the same shape and the tests | `httptest` 上の実handlerでsessionの作成・一覧・取得が通る。401・404・接続失敗が決めた終了codeになり、tokenが引数にも出力にも現れない / Session create, list and show pass against the real handler under `httptest`. 401, 404 and connection failure give the agreed exit codes, and the token appears in neither arguments nor output |
| S4-2 | serverが知らない状態名を返したら。 / What if the server returns an unknown state name? | 本人 / User · turnの送信・照会・取消を行うclientと契約型 / The client operations for submitting, looking up and cancelling turns, with their contract types | serverと同じfixtureで検証し、未知の状態と非互換schemaでは送信を止めて専用の終了codeを返す / Verified with the server's fixtures. An unknown state or incompatible schema blocks sending and returns its own exit code |
| S4-3 | 待っている間にCtrl+Cを押したら、turnはどうなるか。 / What happens to the turn when you press Ctrl+C while waiting? | 本人 / User · `send` の待機と回復。request IDの生成と表示、照会、中断、同じIDでの再送 / Waiting and recovery in `send`: generating and printing the request ID, lookup, interruption and replay under the same ID | 二重送信は一度だけ受理。応答喪失後に同じIDで同じturnが返り、追加生成0回。中断後もturnは続き、照会できる。busyで自動再送0回 / A double submit is admitted once. After a lost response the same ID returns the same turn with zero extra generations. The turn continues after an interrupt and can be looked up. Busy causes zero automatic resends |
| S4-4 | Bの回答後に `--model` を省くと、どのモデルが答えるか。 / Which model answers when `--model` is omitted after B replies? | 本人 / User · [次のモデル選択](#next-model)と、`session show --conversation` からの回復 / [Next-model selection](#next-model) and recovery from `session show --conversation` | Bの回答後は省略時にB。完了回答がない時と許可外の時は送信せず指定を求める。request IDを失っても受理済みturnを一覧から見つけ、自動送信0回 / B is used when omitted after its reply. With no completed reply or a disallowed model, nothing is sent and the CLI asks for a model. An admitted turn is found in the list after its request ID is lost, with zero automatic submissions |
| S4-5 | 出力を別のprogramが読むなら、何を約束するか。 / What do you promise when another program reads the output? | 共同 / Shared · 本人が端末の判定、制御文字のescape、本文の3つの入力経路を書く。assistantは状態ごとの表示文言と `--json` のfixtureを書く / The user writes terminal detection, control-character escaping and the three input paths for message text. The assistant writes the per-state wording and the `--json` fixtures | `--json` がfixtureと一致し、stdoutは結果のみ。日本語の本文が引数・stdin・fileで往復一致（Windows）。回答中の制御文字が端末で解釈されない / `--json` matches the fixtures and stdout carries only the result. Japanese text round-trips through arguments, stdin and files on Windows. Control characters in a reply are not interpreted by the terminal |
| S4-6 | 確認に答えられないscriptは、削除を実行してよいか。 / May a script that cannot answer a prompt run a deletion? | 共同 / Shared · 本人が削除完了の確認とexportの競合処理を書く。assistantが出典の表示、確認prompt、file出力を書く / The user writes deletion-completion checking and export conflict handling. The assistant writes source display, the confirmation prompt and file output | 訂正の出典 `user2` を表示できる。`--yes` なしの非対話削除は拒否。削除後は会話と記憶を取得できない。記憶更新待ち中のexportは失敗として伝わる / The correction's source `user2` is shown. Non-interactive deletion without `--yes` is refused. Conversation and memory are unavailable after deletion. Export during a pending memory update is reported as a failure |
| S4-7 | buildしたbinaryでも同じ結果になるか。 / Does the built binary give the same result? | assistant · buildしたbinaryに対するE2E検証。本人は失敗がどの層で起きたかを切り分ける / assistant · End-to-end verification against the built binary. The user isolates which layer a failure comes from | 合成modelでCLI経由のA → B → A、失敗、取消が通る。S4の機能受入 / A → B → A, failure and cancellation pass through the CLI against synthetic models. This is the functional acceptance of S4 |
| S4-8 | 別の機械のprogramは、tokenを盗まれずにどう届くか。 / How does a program on another machine reach the API without its token being stolen? | 共同 / Shared · 本人が到達範囲を決め、Go以外の言語（Pythonの標準libraryなど）で最小の呼出しprogramを書く。assistantがOpenAPI fileと照合testを書く / The user decides the reach and writes a minimal calling program in a language other than Go, such as Python's standard library. The assistant writes the OpenAPI file and its drift test | Go以外の言語のprogramがA → B → Aを通す。test用の中継で要求を記録し、平文HTTPではtokenがそのまま見えることを確かめる。OpenAPIとfixtureが一致 / A non-Go program completes A → B → A. A test-only relay records the request and shows the token readable under plain HTTP. The OpenAPI file matches the fixtures |
| S4-9 | 攻撃する側なら、どこから試すか。 / Where would an attacker start? | 共同 / Shared · 本人がfuzz対象を1本、他所有者を拒否するtestを1本自分で書き、点検表を一項目ずつ確かめて見つけた問題を直す。assistantは残りの回帰testを書く / The user writes one fuzz target and one test denying another owner, works through the checklist item by item and fixes what it finds. The assistant writes the rest of the regression suite | 全routeで他所有者が404、未認証が401。fuzzで500とpanicが0件。点検表の各項目に合格・不合格・対象外と証拠がある。S4の受入で、研究UIを加える前の関門 / Every route gives 404 to other owners and 401 without authentication. Fuzzing produces zero 500s and panics. Each checklist item is marked pass, fail or not applicable with evidence. This accepts S4 and gates the research UI |

**Epicの受入 / Epic acceptance:** CLIだけで同じ会話の切替、二重送信、応答喪失後の回復、失敗・取消、出典、export、削除。Go以外の言語のprogramからの呼出し。安全性の点検に合格。これが研究UIの前の関門。 / Using only the CLI: switching within one conversation, double submit, recovery after a lost response, failure and cancellation, sources, export and deletion. A program in a language other than Go calls the API. The security review passes. This is the gate before the research UI.

### S5 再現性と更新 / Reproduction and upgrades

| ID | 問い / Question | 成果物と担当 / Deliverable and author | 完了条件 / Done when |
| --- | --- | --- | --- |
| S5-1 | この結果はどのcodeとmodelから出たか。 / Which code and model produced this result? | 共同 / Shared · 本人がmanifestの項目を決め、hashを計算してmanifestを出力する処理を書く。assistantはS4と同じ型のrunnerのCLIを書く / The user decides the manifest contents and writes hash computation and manifest output. The assistant writes the runner CLI in the same shape as S4 | manifestからcode・model・設定・caseを特定できる / Code, model, configuration and case are identifiable from the manifest |
| S5-2 | 途中で止まった実行をどこから再開するか。 / Where does an interrupted run resume? | 本人 / User · 再開できる再生処理 / Resumable replay | 中断と再開の後も結果が重複・欠落しない / Results neither duplicate nor go missing after interruption and resume |
| S5-3 | この1秒は何に使われたか。 / What was this second spent on? | 本人 / User · 段階別の計測と欠測理由の出力 / Per-stage measurements and missing-data reasons | fakeに与えた既知の遅延とtoken数が出力と一致 / Known delays and token counts given to fakes match the output |
| S5-4 | 完了した例だけで平均してよいか。 / May you average only the completed runs? | 本人 / User · JSONLからCSVへの集計 / Aggregation from JSONL to CSV | 小さな例の手計算と集計結果が一致し、未到達probeが分母に残る / A hand-calculated small example matches the aggregate, and unreached probes stay in the denominator |
| S5-5 | 新しい版で古い実行を再現できるか。 / Can a new version reproduce an old run? | 本人 / User · 旧版からの復元の実演と開発pilot / A restore drill from the previous version and a development pilot | 復元後に同じ会話を取得でき、pilotの失敗・欠測・実行条件を記録。S5の受入 / The same conversation is retrievable after restore, and pilot failures, missing data and conditions are recorded. This accepts S5 |

**Epicの受入 / Epic acceptance:** fakeで再生・集計が一致し、旧版から復元でき、pilotで失敗・欠測と実行条件を記録。 / Replay and aggregation match with fakes, restore works from the previous version, and a pilot records failures, missing data and run conditions.

### S6 玄界・最終評価・報告 / Genkai, final evaluation and reporting

| ID | 問い / Question | 成果物と担当 / Deliverable and author | 完了条件 / Done when |
| --- | --- | --- | --- |
| S6-1 | 共有計算機で自分のjobだけをどう守るか。 / How do you protect only your own job on a shared machine? | 本人 / User · 許可後の環境調査、job script、smoke jobの実行。assistantはreviewと記録を行う / The environment audit after authorization, the job script and the smoke run. The assistant reviews and records | 30分以内のsmokeが完了し、環境と消費を記録 / A smoke job completes within 30 minutes with environment and usage recorded |
| S6-2 | 結果を見てから基準を変えるとなぜいけないか。 / Why not change the criteria after seeing results? | 本人 / User · case・rubric・条件・統計手法の固定 / Frozen cases, rubric, conditions and statistical method | 固定物のhashをmanifestに記録 / Hashes of the frozen items recorded in the manifest |
| S6-3 | jobの時間切れで何を失うか。 / What is lost when a job runs out of time? | 本人 / User · 既存runnerでの最終実行 / Final execution with the existing runner | 予定した全runについて、完了または欠測理由がある / Every scheduled run is either complete or has a recorded missing-data reason |
| S6-4 | この差は偶然ではないと言えるか。 / Can you say this difference is not chance? | 本人 / User · 採点と分析 / Scoring and analysis | 方式名を隠した採点、二重採点の一致度、case単位の区間を報告 / Scoring blind to policy, agreement on the double-scored subset and case-level intervals are reported |
| S6-5 | 他の人が同じ結果を出せるか。 / Can someone else reproduce this? | 共同 / Shared · assistantが日英報告を書き、本人が内容と数値を確認する / The assistant writes the bilingual report. The user verifies its content and numbers | manifestから報告の数値を追跡でき、欠測・失敗・未達を含む。S6の受入 / Reported numbers trace to the manifest, including missing data, failures and unmet targets. This accepts S6 |

**Epicの受入 / Epic acceptance:** manifestとcase・rubricのhashで結果を追跡でき、欠測・失敗・未達を再現手順とともに報告。 / Results trace to the manifest and case and rubric hashes, with missing data, failures and unmet targets reported alongside reproduction steps.

### S7 React研究UI（S4の後） / React research UI (after S4)

| ID | 問い / Question | 成果物と担当 / Deliverable and author | 完了条件 / Done when |
| --- | --- | --- | --- |
| S7-1 | このbuildは明日も同じ結果になるか。 / Will this build give the same result tomorrow? | 共同 / Shared · 本人が許可後に雛形を作り、TypeScriptの厳格設定とlockfileの役割を説明できるようにする。assistantは依存とlicenseを技術構成の表に記録する / After authorization the user creates the scaffold and can explain the strict TypeScript settings and the lockfile. The assistant records dependencies and licenses in the technology stack table | lockfileからのbuildが再現し、licenseを[技術構成](#stack)の表に記録 / The build reproduces from the lockfile, with licenses in the [technology stack](#stack) table |
| S7-2 | serverが知らない状態名を返したら。 / What if the server returns an unknown state name? | 本人 / User · API clientと契約型 / The API client and contract types | Goと同じfixtureで検証し、未知の状態では送信を止める / Verified with the Go fixtures, and an unknown state blocks sending |
| S7-3 | 古い照会結果が新しい表示を上書きしないか。 / Can an old poll overwrite a newer view? | 本人 / User · 入力欄と状態表示を持つChat画面 / A Chat view with a composer and status | 古い結果を破棄し、二重送信が一度だけ受理される / Stale results are discarded, and a double submit is admitted once |
| S7-4 | 再読込の後、送信済みの要求をどう見つけるか。 / How do you find a submitted request after reload? | 本人 / User · [次のモデル選択](#next-model)と再読込時の回復 / [Next-model selection](#next-model) and recovery on reload | Bの回答後はBのまま。再読込で受理済みturnを表示し、自動送信0回 / B stays selected after its reply. Reload shows the admitted turn with zero automatic submissions |
| S7-5 | 削除したはずの会話が画面に残らないか。 / Does a deleted conversation linger on screen? | 共同 / Shared · 本人が削除後のcache無効化とexportの状態処理を書く。assistantが出典表示と確認dialogを書く / The user writes cache invalidation after deletion and export state handling. The assistant writes the source display and confirmation dialog | 訂正の出典を開け、削除後は会話と記憶がcacheから消える / The correction's source opens, and conversation and memory leave the cache after deletion |
| S7-6 | 日本語の変換確定のEnterで送信されないか。 / Does Enter during Japanese conversion submit the message? | 共同 / Shared · 本人がIMEの変換中の判定、focusの移動と復帰を書く。assistantは日英の文言と狭幅のtestを書く / The user writes IME composition handling and focus movement and restoration. The assistant writes the JA/EN copy and narrow-layout tests | 変換中のEnterで送信されず、keyboardだけで全操作でき、320pxで横overflowなし / Enter during conversion does not submit, every action works by keyboard and 320px has no horizontal overflow |
| S7-7 | UIとAPIを同じoriginで配る理由は。 / Why serve the UI and API from one origin? | 本人 / User · `go:embed` での静的build配信とContent Security Policy。assistantはE2E testを書く / Static-build serving with `go:embed` and the Content Security Policy. The assistant writes the end-to-end tests | fake modelでのE2EでA → B → A、失敗、取消が通る。S7の機能受入 / End-to-end A → B → A, failure and cancellation pass against fake models. This is the functional acceptance of S7 |
| S7-8 | モデルの回答にscriptが入っていたら、browserは実行するか。 / If a model reply contains a script, will the browser run it? | 共同 / Shared · 本人がtokenの置き場所と回答の表示方法を決めて実装し、安全headerのmiddlewareを書く。assistantがbrowserの安全性testを書く / The user decides and implements where the token lives and how replies are rendered, and writes the security-header middleware. The assistant writes the browser security tests | scriptを含む合成の回答が実行されない。別originからの要求と埋込みが拒否される。S4-9の点検をbrowserの項目込みで再実行する。S7の受入 / A synthetic reply containing a script does not execute. Requests and framing from another origin are refused. The S4-9 review is rerun with the browser items. This accepts S7 |

**Epicの受入 / Epic acceptance:** 同じ会話で切替、再認証後の再読込、二重送信、失敗・取消、削除後のcache除去。日英・IME・keyboard・狭幅。scriptを含む回答が実行されない。 / Switching within one conversation, reload after reauthentication, duplicate submit, failure and cancellation, and cache removal after deletion, plus JA/EN, IME, keyboard and narrow layouts. A reply containing a script does not execute.

### 任意 / Optional

| ID | 問い / Question | 成果物と担当 / Deliverable and author | 完了条件 / Done when |
| --- | --- | --- | --- |
| U1 | 第三者UIを繋ぐ必要があるか。 / Is a third-party UI needed? | 必要な時だけ互換adapterとsession bindingを設計 / Design a compatibility adapter and session binding only when needed | 主評価はnative APIのまま / Primary evaluation stays on the native API |

<a id="decisions"></a>

## 決定記録 / Decision log

「利用者」は利用者の決定、「提案」はassistantの提案で未確定です。決定した事項は対応するbacklog項目の型・testに反映します。

"User" marks the user's decision and "proposal" marks an unconfirmed assistant proposal. Settled decisions are reflected in the types and tests of the matching backlog item.

### 方向 / Direction

- 2026-12-09 利用者：1週間のSprintによる敏捷開発。文書はREADME、PLAN、AGENTS、LICENSEに絞る。 / User: agile development in one-week sprints. Documentation is limited to README, PLAN, AGENTS and LICENSE.
- 2026-11-27 利用者の報告：教員の方針は、まずCLIとAPIで検証し、UIはその後（S7）。他の人のprogramも同じHTTP・JSONのAPIを呼ぶ。言語別SDKは作らず、OpenAPI fileを一つ保つ（提案）。OpenAI互換routeは置かない。 / User-reported supervisor direction: verify through the CLI and API first, and add the UI afterwards (S7). Other people's programs call the same HTTP and JSON API. No per-language SDKs; keep one OpenAPI file (proposal). No OpenAI-compatible route.
- 2026-11-27 利用者：安全対策を層ごとに置き、各対策にtestを付ける。何を守りどこまで行うかは本人が決め、middlewareも本人が書く。 / User: layer the security controls, each with a test. The user decides what to protect and how far, and writes the middleware.
- 2026-11-18 利用者：Goは段階的にmodule化する。L4までは一つのprocessで受け入れ、adapterなど実際の境界が必要になった時にpackageを抽出する（最初はS2-3）。 / User: incremental Go modularization. Accept through L4 in one process, and extract packages when a concrete boundary such as an adapter appears (first at S2-3).
- 2026-11-08 利用者：研究UIはReact + TypeScript + Vite + Mantine、独自CSSなし。導入とversion固定は未許可。 / User: the research UI uses React + TypeScript + Vite + Mantine without handwritten CSS. Installation and version pinning are not yet authorized.
- 2026-11-06 利用者：A案（Go bridge + Ollama + Mem0 OSS）。教員の承認、玄界のaccountと計算枠は利用者の報告。 / User: Route A (Go bridge + Ollama + Mem0 OSS). Supervisor approval and the Genkai account and allocation are user-reported.
- 2026-11-02 利用者：選定toolはOSS必須で、localで動くこと。本projectはMIT。 / User: selected tools must be OSS and run locally. The project is MIT-licensed.
- 範囲外：一般向けSaaS、学内SSO、多人数の本番運用、file RAG、agent tools、商用API、fine-tuning。 / Out of scope: a public SaaS, campus SSO, multi-user production operation, file RAG, agent tools, commercial APIs and fine-tuning.

<a id="stack"></a>

### 技術構成 / Technology stack

| 層 / Layer | 選択 / Choice | 状態 / Status |
| --- | --- | --- |
| Application | Goの標準package。ORM・web frameworkなし / Go standard packages; no ORM or web framework | 使用中 / In use |
| 正本保存 / Authoritative storage | SQLite（driver候補 `modernc.org/sqlite`） / SQLite (`modernc.org/sqlite` as the candidate driver) | 提案、S2-1で選定 / Proposal; selected at S2-1 |
| 推論 / Inference | Ollama HTTP adapter。provider型をapplicationに出さない / Ollama HTTP adapter, keeping provider types out of the application | 利用者（A案） / User (Route A) |
| 記憶 / Memory | Python worker + Mem0 OSS `Memory`、Qdrant local mode。cloud clientは使わない / Python worker + Mem0 OSS `Memory` with Qdrant local mode; no cloud client | 利用者（A案） / User (Route A) |
| CLI | Goの `flag` と `net/http`、一つの `bridge` binaryに `serve` とclient subcommand / Go `flag` and `net/http`; one `bridge` binary with `serve` and client subcommands | 提案、S4-1 / Proposal; S4-1 |
| 研究UI / Research UI | React + TypeScript + Vite + Mantine | 利用者、S7 / User; S7 |
| 実験 / Experiments | Go runner、JSONL・CSV、versioned JSON設定。CLIと同じclientを使う / Go runner, JSONL and CSV, versioned JSON configuration, using the CLI's client | 提案、S5 / Proposal; S5 |

第三者の依存はまだありません。選定時に、version、license、hash、参照日をこの表の下に記録します（S2-1、S7-1）。 / There are no third-party dependencies yet. When one is selected, record its version, license, hash and access date below this table (S2-1, S7-1).

<a id="turn-states"></a>

### Turnの状態 / Turn states

状態名は `accepted`、`generating`、`answer_saved`、`memory_pending`、`complete`、`failed`、`cancelled`、`recovery_required` の8つです。`running` や `pending` のような別名を作りません。sessionの削除中・削除済みは別の型です（L4-1、L4-2で実装済み）。

The eight state names are `accepted`, `generating`, `answer_saved`, `memory_pending`, `complete`, `failed`, `cancelled` and `recovery_required`. No aliases such as `running` or `pending`. Session deleting and deleted use a separate type (implemented in L4-1 and L4-2).

```mermaid
stateDiagram-v2
    [*] --> accepted
    accepted --> generating
    accepted --> cancelled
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
- 提案（L4-7）：履歴は完了済みのuser・assistantの対を会話順に並べ、今回の発言を一度だけ加える。元の発言と訂正の両方を残す。失敗・取消turnのuser messageは記録に残し、model入力から除く。 / Proposal (L4-7): history is the completed user and assistant pairs in conversation order, followed once by the current message. Both the original statement and the correction stay. User messages of failed or cancelled turns stay recorded and are omitted from model input.

<a id="api"></a>

### API

実装済み：`GET /health`（公開）と、Bearer認証が必要な `GET /v1/models`、`POST /v1/sessions`、`GET /v1/sessions`、`GET /v1/sessions/{id}`。session作成の本文は `{"schema_version":"1","policy_id":"full-history-v1"}` で、未知のfieldと4096 byte超を拒否する。存在しないsessionと他所有者のsessionは同じ404。storeはmemoryのみで、再起動で消える。

Implemented: public `GET /health`, and `GET /v1/models`, `POST /v1/sessions`, `GET /v1/sessions` and `GET /v1/sessions/{id}`, which require Bearer authentication. The session-creation body is `{"schema_version":"1","policy_id":"full-history-v1"}`; unknown fields and bodies over 4096 bytes are rejected. Missing and foreign-owned sessions share a 404. The store is in memory only and is lost on restart.

提案（L4-8以降）：`POST /v1/sessions/{id}/messages`（本文は `schema_version`、`request_id`、`model_id`、`content`。新規は202とLocation）、`GET /v1/sessions/{id}/turns/{request_id}`、`POST .../cancel`、`POST .../reconcile`（暗黙の再生成なし）、`GET /v1/sessions/{id}?view=conversation`（会話の再読込）、`GET .../memories`、`GET .../export`、`DELETE /v1/sessions/{id}`。呼出し側は自分で `request_id` を作って保ち、応答を失ったら同じIDと本文で再送し、409 busyでは自動再送せず、未知の状態名では送信を止める。bodyの `user_id`・`lab_id` は無視し、tokenが所有者を決める。

Proposal (L4-8 onwards): `POST /v1/sessions/{id}/messages` (body `schema_version`, `request_id`, `model_id` and `content`; a new request returns 202 with Location), `GET /v1/sessions/{id}/turns/{request_id}`, `POST .../cancel`, `POST .../reconcile` (no implicit regeneration), `GET /v1/sessions/{id}?view=conversation` (conversation reload), `GET .../memories`, `GET .../export` and `DELETE /v1/sessions/{id}`. A caller creates and keeps its own `request_id`, replays with the same ID and text after losing a response, never resubmits automatically on 409 busy and stops sending on an unknown state name. Any `user_id` or `lab_id` in a body is ignored; the token determines ownership.

error envelope（提案）は `code`、`request_id`、`retryable`、`state` を持ち、stack traceやprompt本文を返さない。401 認証失敗、404 他所有者（存在を明かさない）、409 conflict・busy、422 不正な要求、429 上限超過（L4-11）、503 依存不可・待機上限。現行は413（4096 byte超）、405、500も返す。受理後の失敗はturnの状態で表す。

The error envelope (proposal) carries `code`, `request_id`, `retryable` and `state`, and never returns stack traces or prompt text. 401 authentication failure, 404 for others' objects without disclosing existence, 409 conflict or busy, 422 invalid request, 429 limit exceeded (L4-11), 503 dependency unavailable or waiting bound reached. The current code also returns 413 (over 4096 bytes), 405 and 500. Failures after admission are expressed as the turn's state.

<a id="restart"></a>

### 再起動時の回復 / Recovery on restart（提案、S2-7 / proposal, S2-7）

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

<a id="open-questions"></a>

### 未決事項 / Open questions

右の列は提案で、決めるのは本人です。決めたら上の該当節へ移します。 / The middle column is a proposal and the user decides. Once settled, move the item to the matching section above.

| 問い / Question | 提案 / Proposal | 項目 / Item |
| --- | --- | --- |
| 認可の置き場所 / Where authorization lives | session取得と所有者確認を一つの関数にしてhandlerから呼ぶ / One function combining session lookup and ownership checking, called by handlers | L4-7 |
| 失敗理由の記録 / Recording failure reasons | 終端状態に固定語彙の理由codeを一つ持たせ、error envelopeの `code` と共有 / One reason code from a fixed vocabulary on terminal states, shared with the envelope's `code` | L4-8 |
| 停止時のturnと期限の値 / Turns at shutdown and timeout values | 停止要求の後は受理せず、猶予を超えた生成を `failed` にする。header 5s、read 15s、write 30s、idle 60s、猶予10sの確認 / After a stop request admit nothing, and mark generation that outlasts the grace period `failed`. Confirm header 5s, read 15s, write 30s, idle 60s and a 10s grace | L4-9 |
| 呼出し側ごとの認証 / Per-caller authentication | 呼出し側ごとのtokenと `user_id`。repositoryの外のfileからhashで読む / A token and `user_id` per caller, loaded as hashes from a file outside the repository | L4-10 |
| 濫用の上限 / Abuse limits | 呼出し側ごとのtoken bucketと同時turn数、超過は429と再試行時刻 / Per-caller token bucket and concurrent-turn cap; excess returns 429 with a retry time | L4-11 |
| 保存dataの暗号化 / Encrypting stored data | まずfileの権限とbackupの置き場所、暗号化は脅威の整理の後 / File permissions and backup placement first; decide encryption after the threat model | S2-9 |
| Goとworkerの認証 / Go-to-worker authentication | 起動時に作る共有秘密をloopbackのheaderで渡す / A shared secret generated at startup, passed in a header over loopback | S3-1 |
| 記憶更新が回復しないturn / A turn whose memory update never recovers | 所有者が「記憶未反映で完了」を明示し、出典に記録 / An explicit owner action to complete with memory not applied, recorded in provenance | S3-5 |
| binaryの構成とlocal状態 / Binary layout and local state | `bridge serve` とclient subcommandの一つのbinary。状態fileなし / One binary with `bridge serve` and client subcommands, and no state file | S4-1、S4-3 |
| 待機中のCtrl+C / Ctrl+C while waiting | 待機だけを止め、turnは続ける。取消は `turn cancel` / Stop waiting only and let the turn continue; cancellation is `turn cancel` | S4-3 |
| 他の機械からの到達 / Reach from other machines | loopbackのまま、SSH port forwardingで届ける / Stay on loopback and use SSH port forwarding | S4-8 |
| browserでのtokenの置き場所 / Where the browser keeps the token | memoryだけ。再認証の負担を測ってから `HttpOnly` cookieを検討 / Memory only; consider an `HttpOnly` cookie after measuring the reauthentication burden | S7-8 |
| 統計と採点者 / Statistics and raters | caseごとのpaired bootstrapの区間と二重採点部分のCohen's κ。90%は各方式に別々に適用 / Case-level paired bootstrap intervals and Cohen's κ on the double-scored subset; apply 90% to each policy separately | S6-2 |

<a id="done"></a>

## 完了記録 / Done log

詳しい証拠（基点commit、実行command、test数）は `git show 1b5dc52:PLAN.md` にあります。 / Detailed evidence (base commits, commands and test counts) is in `git show 1b5dc52:PLAN.md`.

| 日付 / Date | 完了 / Done | commit |
| --- | --- | --- |
| 2026-12-10 | L4-6：生成期限、明示取消、遅れた回答の拒否。本人がassistantの参考codeを7つの小さな手順で打ち込み、各手順を `go build ./...` で確認。test（assistant作成、2026-12-08）は [turn_deadline_store_test.go](cmd/bridge/turn_deadline_store_test.go) と [executor_deadline_test.go](cmd/bridge/executor_deadline_test.go)。基点 `6d1ca97`、Windows Go 1.26.0で `go vet ./...` と `go test -race ./... -count=5` 成功。同時の確定と取消の競合は50回中、遅れた回答で `failed` 28・`cancelled` 22、間に合った回答で `complete` 20・`cancelled` 30（一回の観測）。L4-5の三問の自由記述は未実施 / L4-6: generation deadline, explicit cancellation and refusal of late answers. The user typed the assistant's reference code in seven small steps, checking each with `go build ./...`. Tests (assistant-written, 2026-12-08) are [turn_deadline_store_test.go](cmd/bridge/turn_deadline_store_test.go) and [executor_deadline_test.go](cmd/bridge/executor_deadline_test.go). On base `6d1ca97` with Windows Go 1.26.0, `go vet ./...` and `go test -race ./... -count=5` passed. In 50 rounds of concurrent commit and cancel, a late answer gave `failed` 28 and `cancelled` 22, and a timely answer gave `complete` 20 and `cancelled` 30 (one observation). The free-form explanation of the three L4-5 questions is still pending | 本commit / This commit |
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

依存導入、大型modelの取得、有料API、遠隔実行は本人の事前許可が必要です。玄界ではaccount、GPU基盤のOSS適用範囲、配布物、実行権限を確認してからjobを扱います。初期の上限は1 GPU、smoke 30分、開発pilot 60分で、全評価枠はpilotの実測から決めます。

Installing dependencies, downloading large models, paid APIs and remote execution need the user's prior authorization. On Genkai, verify the account, the GPU platform's OSS boundary, artifacts and execution authorization before running jobs. Initial caps are one GPU, 30 minutes for smoke and 60 minutes for a development pilot. The full allocation is sized from the pilot.
