# 04 — HOL Blocking

شرح لمشكلة **Head-of-Line Blocking**: إزاي request أو task ممكن تعطّل طابور كامل وراها جاهز للاستهلاك.

الحلقة بتتتبع (ايوة ٣ ت) مشكلة Head Of Line Blocking خلال التطورات اللي حصلت عالHTTP Protocol:

- مشكلة HOL على الrequest level وازاي ده اتحل بالpipelining فHTTP/1.1
- مشكلة HOL على response level وازاي ده اتحل بالmultiplexing فtalkHTTP/2
- مشكلة HOL على الnetwork level وازاي ده اتحل بالQUIC protocol فHTTP/3

الحقيقة ان المشكلة دي مش خاصة بالhttp ولا بالnetworking بالتحديد.. المشكلة دي ممكن تظهر مع أي system بيتعامل مع queues عموما (مش بالضرورة queue engines/message brokers)

حلها بيبقا حسب السياق.. بس الconcepts دي بتبقى relevant لما نتكلم عن HOL Problem عامة:
- Smarter scheduling algorithm
- Timeouts
- DLQ
- Concurrency

## Resources

- [Head Of Line Blocking — MDN](https://developer.mozilla.org/en-US/docs/Glossary/Head_of_line_blocking)
