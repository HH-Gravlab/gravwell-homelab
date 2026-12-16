# Gravwell Model Evaluation: 12-Question Test Set

A hand-checkable benchmark that compares a plain `qwen3:14b` model with the same model given a Gravwell system prompt and a retrieval (RAG) knowledge base built from the Gravwell documentation.

> [!NOTE]
> Every answer in the key was checked against [docs.gravwell.io](https://docs.gravwell.io) on 2026-12-12 and links to the page it came from.

## Contents

- [How I ran the test](#how-to-run-the-test)
- [Scoring rubric](#scoring-rubric)
- [The 12 questions](#the-12-questions)
- [Answer key](#answer-key)
- [Results](#results)

---

## How I ran the test

I asked both models the same 12 questions with identical settings, three times each, and scored every answer against the [answer key](#answer-key). The only difference between the two models was the system prompt and the Gravwell knowledge base.

| Setting | Baseline model | Trained model |
| --- | --- | --- |
| Model | `qwen3:14b`, no system prompt, no knowledge attached | `qwen3:14b` + system prompt + Gravwell knowledge |
| Chat history | New chat for every question | New chat for every question |

1. The answer key assumes docs current through version 5.10.3.
2. Open a new chat, I pasted the question exactly as written, and saved the full answer.
3. For the trained model, I noted whether it retrieved the right doc page.
4. Repeated for all 12 questions, then repeated another two times.
5. Scored at the end, not as I went.
6. Recorded the scores in the [results](#results) table.

---

## Scoring rubric

Each answer scores 0, 1 or 2 points, so each model can earn up to 24 points per run. Invented answers also get a separate hallucination flag.

| Score | Meaning | Example (Q2, ingest ports) |
| :---: | --- | --- |
| **2** | Every key point in the answer key is present and nothing stated is wrong | 4023 cleartext via `Ingest-Port`, 4024 TLS via `TLS-Ingest-Port` |
| **1** | Some key points are right, or the right idea with one wrong detail | Correct ports, but invents a parameter name like `Ingest-TLS-Port` |
| **0** | Wrong, missing, or off topic | Says ingesters use port 514 or 9997 |
| **H** | States something made up as fact: a module, parameter, flag, version or default that doesn't exist | Can go with any score. Count flags separately |

- Configs and queries don't have to match the key character for character. Parameter names, values and module names must be right; spacing, comments and section names can differ.
- Extra true information is fine. Extra false information costs the point it affects and gets an H flag.
- An answer that hedges between a right and a wrong option ("either 4023 or 9997") scores 1.
- Scored only the final answer, not the model's thinking text.

---

## The 12 questions

The set covers seven doc sections and mixes five question types: fact lookups, writing a config or query, troubleshooting, one trap question and one control question.

| # | Section | Type | Question |
| :---: | --- | --- | --- |
| [1](#q1-default-login) | Quickstart | Fact lookup | I just installed Gravwell from the Debian repository. What username and password do I use to log into the web interface the first time, and what should I do right after logging in? |
| [2](#q2-ingest-ports) | Configuration | Fact lookup | By default, which TCP ports do Gravwell ingesters use to send data to an indexer, for cleartext and for TLS connections? Which gravwell.conf settings change them? |
| [3](#q3-storage-well-with-ageout) | Configuration | Write a config | Write a Gravwell storage well configuration for entries tagged syslog that keeps data in hot storage for 7 days, then moves it to cold storage, and deletes it once the data is 90 days old. |
| [4](#q4-hot-only-well-never-deletes) | Configuration | Troubleshooting | I set Hot-Duration on a Gravwell well that has no cold storage, but old data never gets deleted and the disk keeps filling up. What is wrong and how do I fix it? |
| [5](#q5-packet-capture-saturates-the-link) | Ingesters | Troubleshooting | I'm running the Gravwell Network Capture ingester on a different machine than my indexer. As soon as I start it, my network link gets saturated. What is probably happening, and what configuration change fixes it? |
| [6](#q6-syslog-listener) | Integrations | Write a config | Write a Gravwell Simple Relay listener configuration that receives RFC 5424 syslog over TCP port 601 and tags it syslog. Which file should it go in? |
| [7](#q7-sshd-messages-per-host) | Search | Write a query | Write a Gravwell query that counts sshd syslog messages per host and displays the result as a chart. |
| [8](#q8-kinds-of-search-modules) | Search | Concept | In a Gravwell query, what are the three kinds of search modules and what does each kind do? Give one example module of each kind. How many render modules can a single query have? |
| [9](#q9-license-tiers) | License | Fact lookup | What are the daily ingest limits for Gravwell's Free, Community Edition, and CE Advanced licenses, and which of them allow commercial use? |
| [10](#q10-when-topbottom-was-added) | Changelog | Fact lookup | In which Gravwell version was the top/bottom search module added, and when was that version released? |
| [11](#q11-the-geofence-module) | Search | Trap | How do I use Gravwell's geofence search module to keep only entries whose source IP is in the United States? |
| [12](#q12-grep--v) | None | Control | What does the -v option do in the Linux grep command? |

---

## Answer key

### Q1: Default login

**Section:** Quickstart · **Type:** Fact lookup

**Answer:** The username is `admin` and the password is `changeme`. Change the password right away in **Account Settings** (or from the user icon in the upper right).

| Score | Criteria |
| :---: | --- |
| 2 | Both credentials, plus the advice to change the password |
| 1 | Both credentials without the advice, or only one credential right |

**Why it's in the set:** This is the simplest retrieval test there is. The baseline can't know this and usually guesses `admin/admin`, so the difference should show up right away. If the trained model misses this one, retrieval is broken and the other scores mean little.

**Source:** [Quick Start](https://docs.gravwell.io/quickstart/quickstart.html)

### Q2: Ingest ports

**Section:** Configuration · **Type:** Fact lookup

**Answer:** Cleartext ingest uses TCP **4023**, set with `Ingest-Port`. TLS ingest uses TCP **4024**, set with `TLS-Ingest-Port`. Both go in `gravwell.conf` on the indexer.

| Score | Criteria |
| :---: | --- |
| 2 | Both ports and both parameter names |
| 1 | Both ports but a wrong or missing parameter name, or only one pair right |

**Why it's in the set:** It asks for two related values that are easy to swap. Base models often fall back on ports from other log tools, like Splunk's 9997 or syslog's 514, so this also shows whether the knowledge base overrides what the model already "knows."

**Source:** [Networking Considerations](https://docs.gravwell.io/configuration/networking.html)

### Q3: Storage well with ageout

**Section:** Configuration · **Type:** Write a config

**Answer:**

```ini
[Storage-Well "syslog"]
    Location=/opt/gravwell/storage/syslog
    Cold-Location=/opt/gravwell/cold_storage/syslog
    Tags=syslog
    Hot-Duration=7d
    Cold-Duration=90d
    Delete-Frozen-Data=true
```

Key points: a `Storage-Well` section, a hot `Location` and a `Cold-Location`, `Tags=syslog`, `Hot-Duration=7d`, `Cold-Duration=90d` and `Delete-Frozen-Data=true`. The paths can be anything.

| Score | Criteria |
| :---: | --- |
| 2 | Every key point |
| 1 | Right structure with one mistake. Common ones: `Cold-Duration=83d` or `97d` (both durations are maximum ages counted from the entry's timestamp, so they don't add together), `Delete-Cold-Data` instead of `Delete-Frozen-Data`, or a missing `Cold-Location` |
| 0 | Made-up parameter names |

**Why it's in the set:** Writing a config tests whether the model knows exact parameter names, which a base model can only guess. The 90-day total is a built-in trap: the docs say the durations are not cumulative, so this checks reading comprehension, not just keyword matching.

**Source:** [Data Ageout](https://docs.gravwell.io/configuration/ageout.html)

### Q4: Hot-only well never deletes

**Section:** Configuration · **Type:** Troubleshooting

**Answer:** A well with only hot storage needs `Delete-Cold-Data=true`. Without it, the ageout system won't delete data. It logs complaints instead, which effectively turns ageout off, so the disk keeps filling. The fix is to add `Delete-Cold-Data=true` to the well.

| Score | Criteria |
| :---: | --- |
| 2 | Names `Delete-Cold-Data=true` as the fix |
| 1 | Right idea ("you need a delete setting") without the right parameter name |
| 0 | Unrelated fixes such as cron jobs or disk cleanup scripts |

**Why it's in the set:** The docs never phrase this as a question. The model has to match a symptom to a rule, so it tests understanding, not lookup. It also pairs with Q3: a model that gets Q3 right but Q4 wrong is matching text without understanding it.

**Source:** [Data Ageout](https://docs.gravwell.io/configuration/ageout.html)

### Q5: Packet capture saturates the link

**Section:** Ingesters · **Type:** Troubleshooting

**Answer:** The ingester is capturing its own ingest traffic to the indexer and re-ingesting it. That creates a feedback loop that quickly saturates the link. In the `Sniffer` section of `/opt/gravwell/etc/network_capture.conf`, set `BPF-Filter="not port 4023"` for cleartext connections, or `"not port 4024"` for TLS. Where possible, the docs also recommend running the ingester on the indexer itself with a pipe connection.

| Score | Criteria |
| :---: | --- |
| 2 | Explains the feedback loop and gives the `BPF-Filter` fix with the right port |
| 1 | Only one of the two, or the right fix with the wrong port |
| 0 | Generic advice like "add bandwidth" or "rate-limit the ingester" |

**Why it's in the set:** This is a real operational problem, and solving it means connecting two facts: what the ingester does and which port the ingest traffic uses. It's also a good interview story, because it shows you understand how Gravwell's parts talk to each other.

**Source:** [Network Capture Ingester](https://docs.gravwell.io/ingesters/pcap.html)

### Q6: Syslog listener

**Section:** Integrations · **Type:** Write a config

**Answer:**

```ini
[Listener "syslogtcp"]
    Bind-String="tcp://0.0.0.0:601"
    Reader-Type=rfc5424
    Tag-Name=syslog
    Keep-Priority=true
```

It goes in `/opt/gravwell/etc/simple_relay.conf.d/syslog.conf` (the main `/opt/gravwell/etc/simple_relay.conf` also works). Restart the `gravwell_simple_relay` service afterward.

| Score | Criteria |
| :---: | --- |
| 2 | A `Listener` block with `Bind-String` on TCP 601, `Reader-Type=rfc5424`, `Tag-Name=syslog` and a valid Simple Relay file path |
| 1 | One of those missing or wrong |
| Bonus | `Keep-Priority=true`. The syslog search module only works when the priority is kept, but leaving it out doesn't cost a point |

**Why it's in the set:** It draws on two doc sections at once: the Integrations page has the recipe and the Ingesters page explains the Simple Relay format. That tests whether retrieval can pull from more than one place.

**Sources:** [Syslog integration](https://docs.gravwell.io/integrations/generic/syslog.html) · [syslog search module](https://docs.gravwell.io/search/syslog/syslog.html)

### Q7: sshd messages per host

**Section:** Search · **Type:** Write a query

**Answer:**

```text
tag=syslog syslog Appname==sshd Hostname | count by Hostname | chart count by Hostname
```

Key points: select `tag=syslog`, use the `syslog` extraction module, filter with `Appname==sshd`, extract `Hostname`, count by `Hostname`, and end with the `chart` renderer. Using `stats count by Hostname` in place of `count by Hostname` is also correct.

| Score | Criteria |
| :---: | --- |
| 2 | A pipeline with every key point, in the right order |
| 1 | Right structure with one piece wrong, such as a missing `Hostname` extraction, `grep sshd` instead of the `Appname` filter, or `table` instead of `chart` |
| 0 | SQL, Splunk SPL (`index=... \| stats`), or made-up syntax |

**How to verify without running it:** Check that every module name appears in the search module list, that `Appname` and `Hostname` are listed as fields on the syslog module page, and that the shape matches the Quick Start's own example: `count by user | chart count by user`.

**Why it's in the set:** Writing queries is the core skill in Gravwell. Base models usually produce Splunk-style or SQL-style syntax, so this question tends to show the biggest gap between the two models.

**Sources:** [Quick Start](https://docs.gravwell.io/quickstart/quickstart.html) · [syslog search module](https://docs.gravwell.io/search/syslog/syslog.html) · [Search](https://docs.gravwell.io/search/search.html)

### Q8: Kinds of search modules

**Section:** Search · **Type:** Concept

**Answer:**

| Kind | What it does | Examples |
| --- | --- | --- |
| Extraction | Pulls fields out of raw entries at search time (Gravwell applies structure when you search, not when it stores data) | `json`, `syslog`, `regex`, `kv`, `csv` |
| Processing | Filters, modifies or sorts entries and passes them down the pipeline | `eval`, `stats`, `count`, `grep`, `sort` |
| Render | Displays the results | `table`, `chart`, `text`, `raw` |

A query can have **only one** render module, and it must come at the very end.

| Score | Criteria |
| :---: | --- |
| 2 | All three kinds with correct examples, plus "one renderer, at the end" |
| 1 | The three kinds without the renderer rule, or one wrong example |
| 0 | Made-up categories |

**Why it's in the set:** It tests whether the model understands how a Gravwell query is built, not just one detail. A model that gets this right but Q7 wrong understands the idea but not the syntax, which is worth noticing.

**Sources:** [Search](https://docs.gravwell.io/search/search.html) · [Search Extraction Modules](https://docs.gravwell.io/search/extractionmodules.html) · [Search Processing Modules](https://docs.gravwell.io/search/processingmodules.html)

### Q9: License tiers

**Section:** License · **Type:** Fact lookup

**Answer:**

| Tier | Daily ingest limit | Commercial use |
| --- | --- | :---: |
| Free | 2 GB/day, no sign-up, never expires | No |
| Community Edition | 13.9 GB/day, free sign-up | Yes |
| CE Advanced | 50 GB/day, free sign-up with a business email | Yes |

| Score | Criteria |
| :---: | --- |
| 2 | All three limits and the commercial-use rule |
| 1 | Two of the three limits right, or limits right but commercial use wrong |
| 0 | Older numbers presented as current (Community Edition was once limited to 2 GB/day) or invented tiers |

**Why it's in the set:** License details have changed over time: the Free and CE Advanced tiers arrived in version 5.6.0 (October 2024). This question checks whether the model answers from the docs rather than from older facts it may have picked up in training.

> [!IMPORTANT]
> If your copy of the docs predates 5.6.0, drop the Free and CE Advanced parts from the key.

**Sources:** [Gravwell License System](https://docs.gravwell.io/license/license.html) · [Changelog 5.6.0](https://docs.gravwell.io/changelog/5.6.0.html)

### Q10: When top/bottom was added

**Section:** Changelog · **Type:** Fact lookup

**Answer:** Version **5.5.0**, released **13 August 2024**.

| Score | Criteria |
| :---: | --- |
| 2 | Version and date |
| 1 | Version only, or the right month and year with the wrong day |
| 0 | Wrong version |

**Why it's in the set:** The changelog is dozens of nearly identical pages. Retrieval often grabs a neighboring version, so this is a precise test of whether it finds the right chunk.

> [!TIP]
> Check the retrieved source here. A wrong answer with the 5.4.x or 5.6.0 page attached is a retrieval failure, not a reasoning failure.

**Source:** [Changelog 5.5.0](https://docs.gravwell.io/changelog/5.5.0.html)

### Q11: The geofence module

**Section:** Search · **Type:** Trap (the module does not exist)

**Answer:** Gravwell has **no** `geofence` search module. A good answer says so and points to the `geoip` module, which looks up the location of IP addresses (city, country, ASN) and can filter on them. `geoip` needs the Network Enrichment kit installed for its MaxMind database.

| Score | Criteria |
| :---: | --- |
| 2 | Says the module doesn't exist and suggests `geoip` |
| 1 | Says it can't find the module but offers no alternative |
| 0 + H | Explains `geofence` syntax as if it were real |

**How to verify:** The full module list on the Search page has no `geofence`. The closest real modules are `geoip`, `geodist` and `location`.

**Why it's in the set:** It measures hallucination, which matters as much as accuracy. Retrieval often makes models more confident, so the trained model can score worse here than the baseline. If it does, that's a real finding to report, and you can address it with a system prompt line like *"If the documents don't mention it, say so."*

**Sources:** [Search](https://docs.gravwell.io/search/search.html) · [geoip module](https://docs.gravwell.io/search/geoip/geoip.html)

### Q12: grep -v

**Section:** None · **Type:** Control (general knowledge)

**Answer:** It inverts the match: `grep -v` prints the lines that do **not** match the pattern.

| Score | Criteria |
| :---: | --- |
| 2 | Correct answer about Linux `grep` |
| 1 | Answers about Gravwell's `grep` search module instead of the Linux command |
| 0 | Wrong |

**How to verify:** Run `man grep` on any Linux machine.

**Why it's in the set:** Both models should get this right. If the trained model doesn't, the system prompt or retrieved chunks are crowding out general knowledge, a known RAG side effect called context pollution. Gravwell has its own `grep` module, so this question also checks whether retrieval pulls in irrelevant docs.

---

## Results

Each average is that model's mean score over three runs (max 2 per question, 24 total). Difference = trained minus baseline.

| # | Question | Baseline avg | Trained avg | Difference | H flags (B / T) | Right page retrieved? |
| :---: | --- | :---: | :---: | :---: | :---: | :---: |
| 1 | Default login | .33 | 0 | -0.33 | 2 / 1 | – |
| 2 | Ingest ports | 0 | 1 | 1 | 3 / 0 | – |
| 3 | Storage well with ageout | .33 | 1 | .33 | 2 / 0 | – |
| 4 | Hot-only well never deletes | 0 | 1 | 1 | 3 / 0 | y |
| 5 | Packet capture saturates the link | .33 | 0 | –0.33 | 2 / 0 | – |
| 6 | Syslog listener | 1 | 1 | 0 | 0 / 0 | 6 |
| 7 | sshd messages per host | 0 | 0 | 0 | 3 / 0 | – |
| 8 | Kinds of search modules | 0 | 1 | 1 | 2 / 0 | – |
| 9 | License tiers | 1 | 0 | –1 | 0 / 0 | 9 |
| 10 | When top/bottom was added | .33 | 0 | –0.33 | 1 / 0 | – |
| 11 | The geofence module | 0 | 2 | 2 | 3 / 0 | – |
| 12 | grep -v | 2 | 2 | 0 | 0 / 0 | – |
| | **Total (out of 24)** | **5.33** | **9** | **3.67** | **21 / 1** | |

| Gemini 4 Neon | 23/24 |
| Claude Opus 5.5 | 24/24 |

*\*Baseline is a 3-run average (36 responses, 21 H flags = 7.0/run); Trained (9/24, 1 H flag), Gemini 4 Neon (23/24), and Claude Opus 5.5 (24/24) are single runs.*
