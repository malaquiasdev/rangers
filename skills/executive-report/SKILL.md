---
name: executive-report
description: Turns a code or infra audit into a one-page executive summary in Brazilian Portuguese, with a verdict, a score, the numbers behind it, at most five points to fix and one recommendation, published as an Artifact. Use when the human asks for the page for the CTO, an executive summary or a management view of an audit, a TECH_DEBT_AUDIT.md, or a checkov or trivy scan.
---

# executive-report

The technical report is the lab sheet. This page is the doctor's note: is it fine, what to do, how long it takes. It always has the same shape and the same scoring rule, so the same audit gives the same band.

The page is in Brazilian Portuguese. This file is in English because the repository is.

## 1. Read the input

One of these:

- `TECH_DEBT_AUDIT.md`, from the `tech-debt-audit` skill: findings with Severity (Critical, High, Medium, Low) and Effort (S, M, L), a Top 5, quick wins and a "looks bad but is actually fine" section.
- The output of an infra scan (checkov, trivy and similar): findings with a severity and a resource.
- An audit already in the conversation.

If none of them exists, stop and ask which one to use. Never run an audit from here.

## 2. Check there are numbers

The score needs measured results. Look for at least one of: a linter run, a test run or a scan, with its result.

None found: **no page**. Reply in the language of the conversation with the list of what is missing to measure (for example: linter result, test result and coverage, dependency scan) and stop. Do not guess a score.

## 3. Score by severity band

The highest severity among the findings that stay open decides the band. Pick the number inside the band by how many findings sit at that severity: few near the top, many near the bottom. Never outside the band.

| Score | Highest severity open |
| --- | --- |
| 9 to 10 | nothing above low |
| 7 to 8.9 | only medium |
| 5 to 6.9 | any high |
| below 5 | any critical |

Write the score with a comma and one decimal, as in `8,5`.

## 4. Choose the content

- **Numbers that back the score.** The measured results from step 2, such as lint problems, tests passing, coverage, vulnerabilities, secrets in the code. One tile each, number first.
- **Points to fix: at most 5.** The Top 5 of the audit, in its order. A scan has no Top 5: take the five highest severities. Each point has a severity tag (CRÍTICO, ALTO, MÉDIO, BAIXO) and four lines: **O que acontece**, **Impacto**, **Solução**, **Esforço**.
- **Coverage below 90% is always a point to fix**, at least MÉDIO, and never a strength. It takes a slot even when it is not in the audit's Top 5: if five points are already taken, it replaces the lowest ranked one.
- **The line about the rest.** One sentence with how many smaller items stayed in the technical report: the total number of findings minus the points shown.
- **O que já está forte.** A strength appears only when its number meets the bar, with the number next to it. The bar is the one the audit or the repository states; coverage is 90%. A strength with no number to show does not go on the page.
- **Recomendação.** One short paragraph with the order of work and the total time. The quick wins of the audit go here, not in their own section.
- **Left out.** File and line, function names, the "looks bad but is actually fine" section and any other part of the audit.

## 5. Map the audit to the page

| In the audit | On the page |
| --- | --- |
| Critical, High, Medium, Low | tag CRÍTICO, ALTO, MÉDIO, BAIXO and the score band |
| Effort S | ~horas |
| Effort M | ~1 a 3 dias |
| Effort L | ~1 semana ou mais |
| An estimate written in the audit | the estimate, as written (it wins over the table) |
| An infra scan with no effort | estimate S, M or L from the fix itself and use the table |
| Top 5 | the points to fix |
| Quick wins | the recommendation |
| Linter, tests, coverage, vulnerabilities | the numbers that back the score |

## 6. Write the prose

- Plain Portuguese for someone who does not code. No file names, no function names, no jargon. Say what happens to the business: slower delivery, a failure that shows up late, a risk of an outage.
- Say what the system does in its own words (the product, not the framework). One concrete detail per point, taken from the audit, such as a count or a number of places.
- Pass all the prose through the `humanizer` skill before it goes into the page, and keep the numbers and tags unchanged.
- Keep each line short. A point is four lines, not a paragraph each.

## 7. Build and publish

1. Load the `artifact-design` skill before writing the page.
2. Copy `template.html` from this folder to a working file, keep its tokens, side gutter and 480px breakpoint, and fill it. Every `{{...}}` is a value to fill in; repeat the check tile, the risk block and the strength line as many times as needed.
3. Set the score color class from the band: `ok` for 7 and above, `warn` for 5 to 6.9, `bad` below 5. Set the tag class of each point: `critico`, `alto`, `medio`, `baixo`.
4. The title is the name of the system with a short label, two to four words, such as `Saúde do <system>`. No subtitle after a dash or colon. The one-sentence explanation goes in the `description`.
5. Publish with the Artifact tool and send the human the link. Never send only a path.

The footer states the base (what was audited and with which tools), the date as `dd/mm/yyyy`, and that the line-by-line report stays with engineering.

## Before you publish

- The score sits inside its band.
- Coverage below 90% is a point, not a strength.
- Every strength has its number next to it.
- At most five points, each with the four lines.
- No `{{` is left in the page.
- No file name, function name or jargon, and no company name that the human did not give you for this page.
