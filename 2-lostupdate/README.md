# 02 — Lost Update

مثال Go يعيد إنتاج Lost Update عند تعديل shared mutable state بشكل متزامن،
ويقارن بين الحلول التالية:

- Pessimistic locking باستخدام `sync.Mutex`
- Optimistic locking باستخدام atomic compare-and-swap
- عزل الـstate وامتلاكها من goroutine واحدة باستخدام channels

## التشغيل

غيّر `selectedBoss` في `main.go` لاختيار implementation، ثم شغّل:

```bash
go run .
```
