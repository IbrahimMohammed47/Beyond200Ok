# 03 — Noisy Neighbor

ديمو بيوضّح تأثير **Noisy Neighbor** على وقت تنفيذ workload تانية لما الاتنين يشاركوا نفس الـCPU داخل Docker Desktop. الديمو بيستخدم CPU `0` داخل Docker VM.

## التشغيل

### 0. التجهيز

```bash
docker version
docker pull alpine:3.20
```

### 1. قياس الـvictim لوحده

```bash
/usr/bin/time -p docker run \
  --rm \
  --name victim \
  --cpuset-cpus 0 \
  alpine:3.20 \
  sh -c 'head -c 1073741824 /dev/zero | sha256sum >/dev/null'
```

سجّل قيمة `real`. في التشغيل السابق كانت `3.27s`.

### 2. تشغيل الـNoisy Neighbor

```bash
docker run \
  --detach \
  --name noisy \
  --cpuset-cpus 0 \
  alpine:3.20 \
  sh -c 'sha256sum /dev/zero >/dev/null'
```

```bash
docker stats --no-stream \
  --format 'table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}' \
  noisy
```

المفروض كونتينر `noisy` تستهلك حوالي `100%` من CPU واحد وهي شغالة لوحدها.

```bash
docker exec noisy cat /sys/fs/cgroup/cpu.max
```

المتوقع: `max 100000`، يعني مفيش hard CPU limit.

### 3. قياس الـvictim مع الـNoisy Neighbor

```bash
/usr/bin/time -p docker run \
  --rm \
  --name victim \
  --cpuset-cpus 0 \
  alpine:3.20 \
  sh -c 'head -c 1073741824 /dev/zero | sha256sum >/dev/null'
```

سجّل قيمة `real`. في التشغيل السابق كانت `6.24s`.

من غير limits، كونتينر `noisy` و`victim` عندهم نفس CPU weight، فكل واحدة بتاخد حوالي `50%` من الـCPU وقت التنافس.

### 4. تحديد استهلاك `noisy` بـ25%

```bash
docker update --cpus 0.25 noisy
sleep 3
```

```bash
docker stats --no-stream \
  --format 'table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}' \
  noisy
```

المفروض كونتينر `noisy` تستهلك حوالي `25%`.

```bash
docker exec noisy cat /sys/fs/cgroup/cpu.max
```

المفروض: `25000 100000`، يعني كونتينر `noisy` تقدر تستخدم 25% من CPU واحد.

### 5. قياس الـvictim بعد تحديد الاستهلاك

```bash
/usr/bin/time -p docker run \
  --rm \
  --name victim \
  --cpuset-cpus 0 \
  alpine:3.20 \
  sh -c 'head -c 1073741824 /dev/zero | sha256sum >/dev/null'
```

سجّل قيمة `real`. في التشغيل السابق كانت `4.26s`.

| السيناريو | الـCPU المتاح تقريبًا للـvictim | النتيجة السابقة |
| --- | ---: | ---: |
| `victim` لوحده | 100% | 3.27s |
| `victim` مع `noisy` | 50% | 6.24s |
| `victim` بعد تحديد استهلاك `noisy` | 75% | 4.26s |

### 6. التنظيف

```bash
docker rm -f noisy victim 2>/dev/null || true
docker ps -a --filter name=
```

اختياري:

```bash
docker image rm alpine:3.20
```

## Resources

- [Noisy Neighbor antipattern — Azure Architecture Center](https://learn.microsoft.com/en-us/azure/architecture/antipatterns/noisy-neighbor/noisy-neighbor)
