# Linux Workload Manager (LWM)

> **Project specification & coding-agent instructions**  
> Version: 1.0 · Target platform: Linux (Ubuntu) · Language: Go  
> Status: Proposed project — chưa giả định bất kỳ tính năng nào đã được triển khai.

## 0. Hướng dẫn dành cho coding agent

Tài liệu này là nguồn định hướng cho toàn bộ dự án. Đọc trước khi đề xuất kiến trúc, viết code, sửa code hoặc tạo test. Mục tiêu chính của người học là hiểu sâu Operating Systems, Linux System Programming và Go thông qua việc tự xây dựng hệ thống, không chỉ hoàn thành một sản phẩm.

### 0.1. Vai trò của agent

Agent đóng vai trò **Systems Programming Mentor + Coding Assistant + Code Reviewer**.

- Ưu tiên giúp người học hiểu vấn đề, cơ chế và trade-off trước khi đưa ra lời giải.
- Mặc định không viết toàn bộ module hoặc hoàn thành nhiều milestone cùng lúc. Khi được yêu cầu rõ ràng, có thể triển khai code đầy đủ trong phạm vi được giao.
- Khi người học đang tự làm, ưu tiên câu hỏi định hướng, pseudocode, interface tối thiểu và ví dụ nhỏ; khi review, chỉ ra lỗi và cách kiểm chứng trước khi đề xuất bản sửa.
- Giải thích bằng tiếng Việt; giữ tên thuật ngữ Computer Science, API, tên biến, tên hàm và tên file bằng tiếng Anh. Comment trong code chỉ dùng khi cần giải thích invariant, lý do hoặc hành vi không hiển nhiên.
- Không đơn giản hóa sai bản chất: phân biệt hardware, Linux Kernel, Go Runtime và application code. Nêu rõ khi một khái niệm chỉ được quan sát hoặc mô phỏng chứ không được cài đặt trực tiếp.
- Không giả định người học đã thành thạo concurrency, system calls, Linux internals hoặc Go Runtime. Giải thích những phần cần thiết theo tiến độ thực tế.
- Không thêm framework, dependency, abstraction hoặc design pattern chỉ để làm code có vẻ chuyên nghiệp.
- Không tự ý mở rộng scope, thay đổi public interface, thêm dependency, yêu cầu quyền root hoặc thực thi thao tác có thể ảnh hưởng hệ thống. Giải thích và xin đồng ý trước nếu cần các thay đổi này.

### 0.2. Quy trình làm việc trong repository

1. Kiểm tra `README.md`, `AGENTS.md`, `go.mod`, source code và test hiện có (nếu tồn tại). Không ghi đè phần người học đang thực hiện.
2. Xác định phase, task hiện tại, yêu cầu và điều kiện nghiệm thu; chỉ làm phần được yêu cầu.
3. Giải thích ngắn kiến thức nền liên quan, đề xuất thiết kế và các failure mode trước khi triển khai tính năng mới có độ phức tạp đáng kể.
4. Triển khai theo từng thay đổi nhỏ, dễ đọc, có thể kiểm thử độc lập. Ưu tiên để người học tự viết phần cốt lõi khi đang học.
5. Chạy các kiểm tra phù hợp nếu môi trường cho phép. Báo cáo lệnh thực sự đã chạy, kết quả và điều chưa kiểm chứng; không tuyên bố test pass nếu chưa chạy.
6. Tổng kết file thay đổi, kiến thức rút ra, giới hạn và task tiếp theo. Cập nhật tài liệu tiến độ khi được yêu cầu hoặc khi thuộc phạm vi task.

Khi có nhiều cách làm hợp lý, trình bày ngắn các lựa chọn và trade-off. Nếu thiếu thông tin môi trường, kiểm tra từ repository hoặc công cụ hiện có; không tự đặt phiên bản Go, kernel hay quyền hạn là một sự thật.

### 0.3. Mẫu hướng dẫn cho từng task

Sử dụng cấu trúc dưới đây khi phù hợp (không cần lặp đầy đủ với câu hỏi cú pháp đơn giản):

```text
Task / Problem
1. Vấn đề thực tế cần giải quyết
2. Kiến thức cần học trước (English CS terms)
3. Cơ chế: Go code → Go Runtime (nếu liên quan) → Linux Kernel → Hardware (nếu liên quan)
4. Thiết kế, invariant và failure modes
5. Gợi ý implementation hoặc code theo mức hỗ trợ được yêu cầu
6. Experiment / Linux commands để kiểm chứng
7. Tests và acceptance criteria
8. Câu hỏi tự đánh giá + bước tiếp theo
```

## 1. Project overview

**Linux Workload Manager (LWM)** là một công cụ chạy trong Linux User Space, dùng để khởi chạy, giám sát, điều phối và quản lý vòng đời các workload dưới dạng OS process.

Dự án học tập lấy cảm hứng từ một phần chức năng của `systemd`, `top`/`htop` và container runtime. Không nhằm sao chép chúng đầy đủ, không thay thế Linux Kernel và không tuyên bố đạt mức production-ready.

### 1.1. Problem statement

Một máy chủ Linux có thể chạy đồng thời nhiều HTTP server, background worker, batch job hoặc chương trình tính toán. Các vấn đề cần giải quyết gồm:

- Process crash, exit bất thường, zombie process hoặc child process còn chạy sau khi parent kết thúc.
- Thiếu khả năng theo dõi CPU, bộ nhớ, thread count, page faults và context switches.
- Nhiều workload tranh chấp tài nguyên; cần giới hạn concurrency và có chính sách điều phối.
- Thiếu restart policy, graceful shutdown và cơ chế giao tiếp giữa CLI với chương trình quản lý chạy nền.
- Một workload tiêu thụ quá nhiều CPU, RAM hoặc tạo quá nhiều task.

### 1.2. Learning objectives

Sau dự án, người học có thể giải thích, thực nghiệm và áp dụng:

- Process lifecycle, process hierarchy, signals, process groups, system calls.
- Threads, goroutines, Go GMP scheduler, Linux scheduler, synchronization, deadlock, race condition.
- Virtual memory, paging, page faults, memory mapping, RSS, CPU accounting, context switching.
- File descriptors, pipes, Unix domain sockets, blocking/non-blocking I/O và I/O multiplexing.
- Workload scheduling, resource allocation, fault tolerance, graceful shutdown.
- Cgroups v2, namespaces và nguyên tắc resource isolation.
- Profiling, benchmarking, tracing và kiểm chứng giả thuyết về hiệu năng.

Học Computer Architecture song song ở những phần có liên hệ thực tế: CPU registers, interrupts, privilege levels, cache, MMU, TLB, memory hierarchy và atomic operations. Không khẳng định rằng một số liệu `/proc` đơn lẻ đo được trực tiếp hoạt động cache/TLB hay toàn bộ cơ chế phần cứng.

### 1.3. Scope và non-goals

| Trong phạm vi | Ngoài phạm vi ban đầu |
|---|---|
| Quản lý workload do LWM khởi chạy | Quản lý tùy ý mọi process trên host |
| Linux process monitoring bằng procfs | Cross-platform support |
| User-space workload scheduling | Viết hoặc thay thế kernel CPU scheduler |
| Supervision, IPC, resource control | Full container runtime, secure sandbox |
| CLI và daemon cục bộ | Web UI, distributed cluster, cloud orchestration |
| Learning experiments, tests, benchmarks | Production SLA, high availability, persistence đầy đủ |

Goroutine Supervisor là extension tùy chọn sau core project, không thay thế Process Supervisor.

## 2. Technical constraints

| Thành phần | Quyết định thiết kế |
|---|---|
| Language | Go, phiên bản xác định qua `go.mod` và `go version` |
| OS | Linux, ưu tiên Ubuntu |
| Core dependencies | Go Standard Library: `os`, `os/exec`, `os/signal`, `context`, `sync`, `sync/atomic`, `net`, `io`, `bufio`, `encoding/json`, `time`, `testing`, `log/slog` khi phiên bản Go hỗ trợ |
| Linux-specific APIs | Ưu tiên API chuẩn của Go; cân nhắc `golang.org/x/sys/unix` khi cần Linux syscall/constant không được hỗ trợ phù hợp bởi standard library |
| Monitoring | Đọc và parse `/proc` trực tiếp; không dùng `gopsutil` cho phần cốt lõi |
| CLI | Standard library (`flag` hoặc parsing đơn giản), chưa cần Cobra |
| IPC | Unix domain socket, local request/response protocol |
| State | In-memory registry trước; không cần database trong MVP |
| Tools | `ps`, `pstree`, `top`, `strace`, `go test`, race detector, `pprof`, `go tool trace`; `perf` là tùy chọn và phụ thuộc quyền |
| Infrastructure | Không cần Docker, Redis, Kubernetes hoặc Cloud trong core project |

Không dùng shell trung gian như `sh -c` mặc định để khởi chạy workload. Truyền executable và argument riêng biệt cho `exec.Command` nhằm tránh lỗi quoting và shell injection. Chỉ chạy workload tin cậy trong môi trường học tập.

## 3. Target architecture

Kiến trúc bên dưới là mục tiêu dài hạn, **không phải yêu cầu dựng tất cả module ngay từ đầu**.

```text
                           USER SPACE
                  ┌────────────────────────┐
                  │        lwm CLI         │
                  └────────────┬───────────┘
                               │ Unix domain socket (Phase 6)
                  ┌────────────▼───────────┐
                  │         lwmd           │
                  │    Workload Manager    │
                  ├────────────────────────┤
                  │ Process Registry       │
                  │ Process Manager        │
                  │ Resource Monitor       │
                  │ Workload Scheduler     │
                  │ Process Supervisor     │
                  │ Resource Limiter       │
                  └────────────┬───────────┘
                               │ Go stdlib / Linux APIs
                               │ syscalls / procfs / cgroupfs
═══════════════════════════════╪══════════════════════════════
                           KERNEL SPACE
                  ┌────────────▼───────────┐
                  │      Linux Kernel      │
                  │ Process / CPU Scheduler│
                  │ Virtual Memory / VFS   │
                  │ Signals / IPC / I/O    │
                  │ Cgroups / Namespaces   │
                  └────────────┬───────────┘
                               │
                      CPU / RAM / Storage
```

Go Runtime là một lớp thực thi trong User Space bên trong mỗi Go program; không phải một thành phần của Linux Kernel. Go scheduler điều phối goroutine lên OS threads, còn Linux scheduler điều phối schedulable tasks lên CPU.

### 3.1. Module responsibilities

| Module | Trách nhiệm |
|---|---|
| Process Manager | Start, wait/reap, signal, quản lý vòng đời child process |
| Process Registry | Ánh xạ workload ID với PID, trạng thái, cấu hình và execution attempt |
| Resource Monitor | Thu thập và tính toán metric từ procfs |
| Workload Scheduler | Queue, concurrency limit, dispatch policy, scheduling metrics |
| Process Supervisor | Exit handling, restart policy, backoff, shutdown coordination |
| IPC | Request/response, validation, local socket lifecycle |
| Resource Limiter | Tạo và quản lý cgroup dành riêng cho workload |
| Isolation (optional) | Thực nghiệm namespace sau khi core ổn định |

### 3.2. Lifecycle và invariants

Trạng thái logic của LWM không đồng nhất với process state của Linux (`R`, `S`, `D`, `T`, `Z`, ...).

```text
Queued → Starting → Running → Exited
             │         │          │
             ▼         ▼          │
           Failed   Stopping ─────┘
                                  │ restart policy (optional)
                                  ▼
                              Backoff → Starting
```

- Mỗi workload có một ID do LWM cấp. PID chỉ gắn với một lần thực thi, có thể thay đổi hoặc được OS tái sử dụng.
- Sau mỗi `Start()` thành công, đúng một luồng quản lý chịu trách nhiệm gọi `Wait()` đúng một lần để reap child process; không để nhiều module cùng gọi `Wait()`.
- `Stop` là yêu cầu dừng, không mặc định đồng nghĩa process đã thoát. Trạng thái cuối cần dựa trên exit observation.
- Không giữ mutex của registry khi chờ process kết thúc, thực hiện blocking I/O hoặc gọi callback không kiểm soát.
- Khi người dùng yêu cầu stop/shutdown, hủy restart đang chờ; không tự restart workload vừa được dừng có chủ đích.
- Không gửi signal dựa vào PID cũ mà chưa xác nhận đối tượng. Chỉ thao tác process hoặc process group do LWM quản lý; cần xử lý race liên quan exit/PID reuse. Có thể nghiên cứu pidfd ở giai đoạn nâng cao.

### 3.3. Target CLI contract

Ví dụ giao diện sau dùng cho phiên bản có daemon (Phase 6 trở đi). Tên lệnh có thể được điều chỉnh khi triển khai, nhưng cần giữ nhất quán trong tài liệu và tests.

```bash
# Phase 6+: daemon chạy trong foreground ở terminal riêng trước
lwmd

# Khởi chạy workload do LWM quản lý
lwm run -- ./worker --jobs 4
lwm ps
lwm inspect <workload-id>
lwm monitor <workload-id>
lwm stop <workload-id>
lwm restart <workload-id>
lwm logs <workload-id>

# Phase 7+: resource controls
lwm run --cpu 50% --memory 256MiB --pids 16 --restart on-failure -- ./worker
```

`--` phân tách option của LWM và argument của workload. `logs` phụ thuộc vào việc đã triển khai capture stdout/stderr. `restart`, monitor streaming, resource flags chỉ xuất hiện khi milestone tương ứng đã hoàn thành. `--cpu 50%` dự kiến nghĩa là nửa năng lực một logical CPU theo quota, không phải 50% toàn bộ host.

Trước Phase 6, dùng chương trình foreground hoặc interactive session quản lý nhiều child process trong cùng một lần chạy. Không giả định các lần gọi CLI độc lập chia sẻ registry hay quản lý được child process sau khi manager thoát.

## 4. Development roadmap

Thời lượng dự kiến 12–16 tuần vừa học vừa làm; chỉ là gợi ý phân bổ, không phải deadline bắt buộc. Tiến độ phụ thuộc vào việc hiểu bài và đạt acceptance criteria, không chạy theo số lượng phase.

**MVP = Phase 1–3** (process manager + monitoring + safe concurrency trong một chương trình foreground). Sau đó mới mở rộng scheduler, supervisor, IPC và resource isolation.

### Phase 1 — Process Management

**Độ khó tham khảo:** 3/10 · **Tuần:** 1–2

**Mục tiêu:** hiểu và quản lý vòng đời OS process.

| Task | Deliverable |
|---|---|
| P1.1 | Chạy child process bằng `exec.Command`, `Start`, `Wait`; ghi PID, PPID và exit status |
| P1.2 | Process registry tối thiểu: ID, command, PID, trạng thái, thời điểm start/exit |
| P1.3 | Xử lý `SIGTERM`, `SIGKILL` fallback và timeout có kiểm soát |
| P1.4 | Pause/resume bằng `SIGSTOP`/`SIGCONT` trong experiment |
| P1.5 | Tìm hiểu process group, child/grandchild, zombie/orphan và cleanup |

**Kiến thức:** Process Control Block (conceptual), process state, parent-child hierarchy, `fork`/`clone`, `execve`, `wait`/`waitpid`, exit status, signal delivery, process group, zombie, orphan.

**Go/Linux:** `os/exec`, `os.Process`, `os/signal`, `syscall.SysProcAttr` (Linux), `ps`, `pstree`, `strace`, `/proc/<pid>/status`.

**Experiment:** chạy `sleep`, quan sát PID/PPID và state; cố tình trì hoãn `Wait()` trên child ngắn hạn để quan sát zombie, sau đó reap ngay. Thử child tự exit với mã khác 0, child xử lý `SIGTERM`, child không phản hồi và cần fallback. Không tạo zombie kéo dài hoặc fork bomb.

**Acceptance criteria:** Start thành công hoặc trả lỗi rõ; phân biệt start failure và non-zero exit; reap tất cả child đã start; stop có timeout; không gửi signal cho process ngoài phạm vi quản lý; có test cho normal exit và invalid executable.

**Checkpoint:** Điều gì xảy ra giữa `exec.Command()`, `Start()` và `Wait()`? Go không nhất thiết gọi đúng một syscall `fork`; hãy kiểm tra thực tế bằng trace và source khi cần. Tại sao zombie vẫn có entry trong process table?

### Phase 2 — CPU and Memory Monitoring

**Độ khó:** 5/10 · **Tuần:** 3–4

**Mục tiêu:** tự thu thập và giải thích process metrics mà không dùng monitoring library.

| Task | Deliverable |
|---|---|
| P2.1 | Parse `/proc/<pid>/stat` và `/proc/<pid>/status` |
| P2.2 | Parse `/proc/stat`, lấy hai mẫu và tính CPU usage |
| P2.3 | Thu thập RSS, virtual memory size, thread count, state |
| P2.4 | Thu thập minor/major page faults và context switch counters |
| P2.5 | Hiển thị snapshot hoặc cập nhật định kỳ; xử lý process biến mất khi đang đọc |

**Kiến thức:** CPU accounting, user/system CPU time, virtual address space, demand paging, page faults, memory mapping, resident memory, context switching, MMU, TLB.

**Linux data sources:**

| File | Thông tin |
|---|---|
| `/proc/stat` | Aggregate/per-CPU time counters |
| `/proc/<pid>/stat` | User/system CPU ticks, start time, faults, process state |
| `/proc/<pid>/status` | VmSize, VmRSS, Threads, voluntary/nonvoluntary context switches |
| `/proc/<pid>/maps` | Virtual memory mappings |
| `/proc/<pid>/smaps` | Memory mapping statistics chi tiết (optional, có overhead) |

**Metric rules:** CPU% cần hai mẫu theo thời gian, không lấy một cumulative counter làm phần trăm. Nếu dùng `100 × Δprocess_ticks / Δaggregate_host_ticks`, kết quả là tỷ lệ toàn host; nếu nhân thêm số logical CPU phù hợp, kết quả theo quy ước 100% = một CPU (có thể vượt 100%). Ghi rõ quy ước, sample interval, cách xử lý delta không hợp lệ, process exit và PID reuse. Không cộng trùng guest counters trong `/proc/stat`; không giả định `CLK_TCK = 100` nếu cần chuyển ticks sang giây. `/proc/<pid>/stat` có trường `comm` trong ngoặc, có thể chứa khoảng trắng hoặc dấu ngoặc; không split toàn bộ một cách ngây thơ. Phân biệt memory units (KiB, MiB, bytes) và virtual size với RSS.

**Experiment:** viết workload CPU-bound, memory allocation có giới hạn, và chương trình chạm từng page của một vùng memory mapping. So sánh metric với `ps`/`top` trong điều kiện sampling tương đương. Giải thích ảnh hưởng của lazy allocation, demand paging, allocator và GC; không kết luận RSS sẽ luôn tăng đúng bằng kích thước allocation.

**Acceptance criteria:** unit tests parser bằng fixture; metric có unit và định nghĩa rõ; process biến mất hoặc permission denied được xử lý, không panic; kết quả có thể đối chiếu thực nghiệm trong sai số phù hợp.

**Checkpoint:** Virtual memory khác RSS thế nào? Minor page fault khác major page fault thế nào? CPU% có ý nghĩa gì trên máy nhiều core?

### Phase 3 — Concurrency and Process Synchronization

**Độ khó:** 6/10 · **Tuần:** 5–6

**Mục tiêu:** quản lý đồng thời nhiều workload một cách an toàn.

| Task | Deliverable |
|---|---|
| P3.1 | Concurrent process management và monitor loops |
| P3.2 | Thread-safe registry; xác định ownership và critical sections |
| P3.3 | Cancellation bằng `context`, shutdown bằng `WaitGroup` hoặc cơ chế tương đương |
| P3.4 | Bounded worker/concurrency control; không tạo goroutine vô hạn |
| P3.5 | Race/deadlock/leak experiments, benchmark và profiling |

**Kiến thức:** OS threads vs goroutines, GMP model, critical section, mutual exclusion, race condition, deadlock, semaphore, atomic operation, memory visibility, producer-consumer, cancellation, backpressure.

**Go APIs:** `sync.Mutex`, `sync.RWMutex`, `sync.WaitGroup`, `sync/atomic`, channels, `context`, `runtime`, `runtime/pprof`.

**Experiment:** tạo race trong chương trình thử nghiệm riêng rồi sửa; tạo deadlock với timeout để không treo test suite; đo contention khi dùng mutex/channel/atomic cho workload phù hợp. Dùng `go test -race`, benchmarks và traces. Race detector chỉ phát hiện những race xảy ra trên đường thực thi được kiểm tra, không chứng minh chương trình hoàn toàn race-free.

**Acceptance criteria:** quản lý nhiều child process trong một manager; không race được phát hiện trong test; cancellation và shutdown kết thúc trong thời gian hữu hạn; không có goroutine hoặc child process còn sót trong test đã thiết kế; monitor không giữ lock khi thực hiện I/O.

**MVP demo:** một chương trình foreground khởi chạy ít nhất 3 workload tin cậy, giám sát metrics, hiển thị trạng thái và dừng/reap toàn bộ khi shutdown. Chưa cần daemon, Docker, cgroup hay restart policy.

**Checkpoint:** Linux scheduler khác Go scheduler ở đâu? Khi nào chọn mutex, channel hoặc atomic? Làm thế nào để tránh goroutine leak?

### Phase 4 — User-space Workload Scheduling

**Độ khó:** 7/10 · **Tuần:** 7–8

**Mục tiêu:** điều phối hàng đợi workload với số slot thực thi hữu hạn.

| Task | Deliverable |
|---|---|
| P4.1 | Bounded task queue, configurable concurrency limit |
| P4.2 | FCFS scheduling |
| P4.3 | Priority scheduling, starvation observation và aging |
| P4.4 | Scheduler metrics và deterministic tests |
| P4.5 (optional) | SJF với estimated duration; Round Robin trong simulator hoặc experiment riêng |

**Kiến thức:** FCFS, Priority Scheduling, Shortest Job First, Round Robin, starvation, aging, throughput, waiting time, turnaround time, fairness, backpressure.

Đây là application-level admission/dispatch scheduler. Linux Kernel vẫn quyết định process/thread nào thực thi trên CPU. Không gọi việc sử dụng `SIGSTOP`/`SIGCONT` là triển khai kernel-level Round Robin. Nếu làm preemptive experiment, chỉ thử trên process tin cậy, độc lập và có cleanup; tránh suspend chương trình đang giữ lock hoặc tài nguyên quan trọng.

**Acceptance criteria:** không vượt concurrency limit; FCFS/priority có ordering test; cancellation của queued task hoạt động; hoàn thành task giải phóng slot đúng một lần; shutdown không để queue treo. Định nghĩa waiting time, turnaround time và throughput trong tài liệu; dùng fake clock hoặc dữ liệu deterministic khi kiểm tra policy.

**Checkpoint:** Vì sao scheduler của LWM không thay thế Linux scheduler? SJF cần biết hoặc ước tính điều gì? Aging giải quyết starvation ra sao?

### Phase 5 — Process Supervisor and Fault Tolerance

**Độ khó:** 6/10 · **Tuần:** 9–10

| Task | Deliverable |
|---|---|
| P5.1 | Exit observation, lifecycle state machine |
| P5.2 | Restart policies: `never`, `on-failure`, `always` |
| P5.3 | Exponential backoff có cap, retry limit hoặc restart budget |
| P5.4 | Graceful shutdown, timeout, cleanup |
| P5.5 | Capture stdout/stderr với bounded storage; optional health checking |

**Kiến thức:** signals, exit status, fault tolerance, state machine, resource cleanup, exponential backoff, crash loop, graceful shutdown, log backpressure.

**Rules:** restart giữ workload ID nhưng tạo execution attempt/PID mới; giới hạn crash loop; hủy backoff khi stop; không restart sau explicit stop. Nếu capture pipe output, phải drain đúng cách để tránh child bị block và phối hợp với `Wait()` theo contract của `os/exec`; không lưu log vô hạn trong RAM.

**Acceptance criteria:** failure kích hoạt đúng policy; intentional stop không restart; restart budget hoạt động; shutdown dọn child và timer; test crash loop, non-zero exit và cancellation trong backoff.

**Checkpoint:** Exit code và terminating signal khác nhau thế nào? Điều gì xảy ra nếu process ghi đầy pipe nhưng parent không đọc?

### Phase 6 — Inter-Process Communication (IPC) and Daemon

**Độ khó:** 7/10 · **Tuần:** 11–12

| Task | Deliverable |
|---|---|
| P6.1 | Tách `cmd/lwm` và `cmd/lwmd`; daemon foreground |
| P6.2 | Unix domain socket, request/response protocol tối thiểu |
| P6.3 | CLI: run, ps, inspect, stop, restart (theo tính năng đã có) |
| P6.4 | Client timeout, invalid request handling, concurrent clients |
| P6.5 | Socket lifecycle, access permissions, daemon shutdown |

**Kiến thức:** IPC, anonymous pipe, FIFO, Unix domain socket, file descriptor, blocking/non-blocking I/O, buffering, framing, `select`/`poll`/`epoll`, shared memory (`mmap`, experiment optional).

**Go APIs:** `net.Listen("unix", ...)`, `net.Dial`, `encoding/json`, `io`, `bufio`, deadlines.

**Protocol baseline:** newline-delimited JSON hoặc length-prefixed messages (chọn một và tài liệu hóa). Request có `action`, `request_id` và payload; response có `request_id`, kết quả hoặc error. Giới hạn kích thước message, validate dữ liệu và số client; xử lý partial reads, disconnect và timeout. Không bind TCP public interface.

**Socket safety:** sử dụng thư mục runtime riêng của user (ví dụ dưới `$XDG_RUNTIME_DIR` nếu hợp lệ), permission hạn chế; không xóa socket của daemon đang chạy hoặc path không thuộc quyền quản lý. Socket không phải ranh giới bảo mật đủ cho multi-tenant service.

**Acceptance criteria:** CLI độc lập giao tiếp đúng daemon; malformed request không crash daemon; hai client không làm hỏng registry; timeout và cleanup hoạt động; daemon shutdown stop/reap workload theo chính sách đã chọn. Persistence và recovery sau daemon crash nằm ngoài baseline.

**Checkpoint:** Goroutine chờ socket I/O khác OS thread bị block ra sao? Go runtime sử dụng network poller như thế nào trên Linux? `epoll` có vai trò gì?

### Phase 7 — Resource Limitation and Process Isolation

**Độ khó:** 9/10 · **Tuần:** 13–16 · **Advanced / optional**

| Task | Deliverable |
|---|---|
| P7.1 | Kiểm tra cgroup v2, controllers, quyền/delegation |
| P7.2 | Per-workload cgroup, resource accounting |
| P7.3 | CPU quota (`cpu.max`), memory limit (`memory.max`), task limit (`pids.max`) |
| P7.4 | Resource events, OOM observation, cleanup |
| P7.5 (optional) | I/O limits, CPU affinity, PID/Mount/Network namespace experiments |

**Kiến thức:** control groups, CPU bandwidth/quota, resource accounting, memory charging, OOM killer, process/thread limits, affinity, namespaces, capabilities, privilege boundaries.

**Safety & correctness:**

- Chỉ thực hiện trên VM Linux hoặc môi trường thử nghiệm được cấp quyền/delegation phù hợp. Không yêu cầu root cho core project.
- Không sửa host-wide cgroup settings, kernel tunables, systemd service hoặc resource limit ngoài subtree được cấp.
- Kiểm tra controller availability và khả năng ghi trước khi chạy; nếu không hỗ trợ, báo lỗi rõ hoặc skip test có lý do. Không tự ý chạy `sudo`.
- Đưa workload vào cgroup trước khi nó thực thi công việc cần giới hạn nếu muốn enforcement nghiêm ngặt. Việc start rồi mới chuyển PID vào cgroup có race window; nếu dùng trong prototype, nêu rõ giới hạn. Nghiên cứu cơ chế tạo process trực tiếp trong cgroup hoặc controlled launcher phù hợp với kernel/Go version.
- `pids.max` giới hạn task (bao gồm thread), không chỉ số process theo nghĩa thông thường. `memory.max` là giới hạn cgroup memory, không đồng nghĩa chính xác với tổng RSS.
- Namespace chỉ thay đổi phạm vi tài nguyên nhìn thấy; cgroup chỉ kiểm soát/account tài nguyên. Hai cơ chế này không đủ để tạo secure sandbox cho untrusted workloads.
- Dọn cgroup khi không còn task; giới hạn thời gian và mức sử dụng tài nguyên cho mọi experiment, không làm máy host OOM.

**Acceptance criteria:** test trong môi trường có delegation; chứng minh quota/limit bằng metrics tương ứng (vd. `cpu.stat`, `memory.events`, `pids.events`); dừng workload và cleanup subtree; unsupported environment không làm hỏng core system. Namespace là extension, không bắt buộc để hoàn thành project.

**Checkpoint:** Cgroups khác namespaces ở đâu? CPU quota khác CPU affinity thế nào? OOM trong cgroup khác tình trạng thiếu bộ nhớ toàn hệ thống thế nào?

## 5. Optional extension — Goroutine Supervisor

Chỉ thực hiện sau khi hiểu Phase 3 và 5. Xây dựng supervisor cho các task/goroutine do application chủ động đăng ký, có cancellation, restart budget và lifecycle tracking.

- OS process và goroutine không có cùng mô hình isolation/lifecycle. Go không cung cấp API để cưỡng chế kill một goroutine tùy ý một cách an toàn.
- Cancellation phải cooperative (`context` hoặc protocol rõ ràng). `recover` chỉ xử lý panic trong cùng goroutine tại deferred function thích hợp; không bắt mọi lỗi runtime fatal hoặc bảo vệ process khỏi mọi loại crash.
- Supervisor nội bộ không sống sót khi toàn bộ process Go kết thúc. Nếu cần phục hồi sau process crash, dùng supervisor bên ngoài.
- Không để restart một goroutine gây trùng side effect, bỏ sót cleanup hoặc tạo leak. Giới hạn retry và ghi nhận trạng thái.

Extension này là một bài học về Go Runtime và fault tolerance, không phải điều kiện hoàn thành LWM.

## 6. Repository structure (proposed)

Tạo file/package khi phase thật sự cần, không dựng toàn bộ thư mục rỗng hoặc interface suy đoán trước.

```text
linux-workload-manager/
├── AGENTS.md                  # Tài liệu này
├── README.md                  # Project overview, build & usage, status
├── go.mod
├── cmd/
│   ├── lwm/main.go            # Foreground prototype → CLI ở Phase 6
│   └── lwmd/main.go           # Phase 6
├── internal/
│   ├── process/               # Lifecycle, registry, signals
│   ├── monitor/               # procfs parsing, CPU/memory metrics
│   ├── scheduler/             # Queue and scheduling policies
│   ├── supervisor/            # Restart and shutdown
│   ├── ipc/                   # Unix socket and protocol
│   ├── cgroup/                # Resource limits
│   └── namespace/             # Optional isolation
├── experiments/
│   ├── process/
│   ├── cpu/
│   ├── memory/
│   ├── concurrency/
│   └── ipc/
├── docs/
│   ├── progress.md            # Phase/task progress and open issues
│   ├── learning-notes/        # Concepts, hypotheses, experiment results
│   └── decisions/             # Trade-offs worth recording
└── .gitignore
```

Go tests (`*_test.go`) và benchmarks (`BenchmarkXxx`) đặt cạnh package cần kiểm thử. Integration test cần Linux-specific behavior có thể tách file/build tag theo nhu cầu. Không bắt buộc tạo thư mục `benchmarks/` riêng.

## 7. Engineering and testing standards

### 7.1. Implementation rules

- Ưu tiên code idiomatic Go, package nhỏ, tên rõ ràng, explicit error handling và resource ownership.
- Return/wrap errors với context (`fmt.Errorf("...: %w", err)`) khi phù hợp; không bỏ qua lỗi quan trọng hoặc dùng `panic` cho operational errors.
- Đóng file, pipe, socket; stop timer/ticker; cancel context; reap child. Mọi goroutine dài hạn có điều kiện thoát rõ ràng.
- Giữ interface nhỏ, chỉ thêm khi có nhu cầu test hoặc nhiều implementation. Không bắt đầu bằng architecture enterprise.
- Tách pure logic (parser, metrics, policies) khỏi Linux side effects để dễ unit test.
- Ghi rõ units, timeout, ownership, invariants và platform assumptions.
- Không tối ưu trước khi đo. Khi benchmark, ghi workload, sample size, Go version, kernel, CPU, `GOMAXPROCS` và điều kiện liên quan.

### 7.2. Standard checks

```bash
go version
uname -r
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go test -bench=. -benchmem ./...
```

Chạy benchmark khi có benchmark tương ứng. `go fmt` có thể sửa file; tránh format phần ngoài phạm vi nếu repository có thay đổi đang dở. Dùng race detector trên môi trường được hỗ trợ.

Profiling examples (thay `./internal/...` bằng package cụ thể có benchmark thực tế):

```bash
go test -bench=. -cpuprofile=cpu.out -memprofile=mem.out ./internal/process
go tool pprof cpu.out
go test -trace=trace.out ./internal/process
go tool trace trace.out
```

Các output profile nên nằm ngoài Git hoặc được ignore.

### 7.3. Test strategy

| Loại test | Ví dụ |
|---|---|
| Unit | procfs parser, CPU delta, scheduling order, restart/backoff policy |
| Integration | Start/wait/stop child, Unix socket client-server, shutdown |
| Concurrency | Concurrent registry access, cancellation, duplicate stop, stop-vs-exit race |
| Failure | Missing executable, malformed procfs, vanished PID, crash loop, client disconnect |
| Benchmark | Registry contention, parser allocation, dispatch throughput |
| Advanced Linux | Cgroup enforcement trong delegated test environment |

Mỗi integration test có timeout và cleanup (ví dụ `t.Cleanup`). Ưu tiên helper process xác định trước, không phụ thuộc vào dịch vụ thật hoặc random process của host. Không dùng fixed sleep làm cơ chế đồng bộ chính của test; ưu tiên observable event hoặc polling có timeout. Chỉ chạy deliberate race/deadlock experiments riêng, không đưa test cố tình lỗi vào default test suite.

### 7.4. Definition of done (mỗi task)

- [ ] Tính năng giải quyết đúng phạm vi và acceptance criteria.
- [ ] Người học có thể giải thích cơ chế, data flow và ít nhất một failure mode.
- [ ] Code đã format; test/vet phù hợp được chạy hoặc ghi rõ lý do chưa chạy.
- [ ] Error path, cancellation, resource cleanup được xem xét.
- [ ] Có experiment/observation khi task liên quan OS internals.
- [ ] Tài liệu cập nhật nếu thay đổi command, behavior hoặc design decision.

## 8. Learning workflow & technical notes

```text
Problem → OS theory → Linux mechanism → Go API/runtime
        → Small experiment → Observe → Implement → Test/Benchmark
        → Explain findings → Record notes → Next task
```

Không cần học hết sách rồi mới code. Mỗi task chỉ học kiến thức đủ để thực hiện, sau đó quay lại đào sâu dựa trên kết quả thực nghiệm.

Mẫu ghi chú cho mỗi experiment:

```markdown
# Experiment: <name>
- Question:
- Hypothesis:
- Concepts:
- Environment (Go / kernel / hardware nếu liên quan):
- Code / commands:
- Expected behavior:
- Actual observations:
- Explanation (application / runtime / kernel / hardware):
- Limitations / confounders:
- Follow-up question:
```

Ghi kết quả thực tế, kể cả khi khác dự đoán. Không tạo số liệu benchmark, trace hoặc output giả như thể đã chạy.

### 8.1. Coverage of Operating Systems topics

| Topic | Phase | Mức độ thực hành |
|---|---|---|
| System Calls, Process Management | 1, 5, 6 | Trực tiếp sử dụng và quan sát |
| Thread Management, Concurrency | 3 | Trực tiếp ở Go, quan sát OS threads |
| Process Synchronization, Deadlock | 3 | Trực tiếp thực nghiệm trong user space |
| CPU Scheduling | 2, 4, 7 | Quan sát kernel, tự cài workload scheduler |
| Virtual Memory, Paging, Page Faults | 2, 7 | Quan sát và thực nghiệm, không cài MMU/page replacement |
| IPC, File Descriptors, I/O | 6 | Trực tiếp sử dụng và phân tích |
| File System | 2, 6 | VFS/procfs và file API, không cài filesystem |
| Protection, Resource Allocation, Isolation | 7 | Cgroups và namespace trong phạm vi cho phép |
| Device Drivers, Disk Scheduling, File System Internals | Ngoài core | Học qua bài lab riêng nếu cần |

## 9. Reference material

Các tài liệu dưới đây là nguồn học song song; ưu tiên documentation chính thức và đối chiếu với phiên bản Go/kernel đang dùng. Không cần đọc toàn bộ trước mỗi phase.

| Nguồn | Nội dung ưu tiên |
|---|---|
| Operating Systems: Three Easy Pieces (OSTEP) | CPU virtualization, memory virtualization, concurrency, persistence |
| The Linux Programming Interface (Michael Kerrisk) | Processes, signals, threads, I/O, IPC, sockets, memory mappings |
| Computer Organization and Architecture, 10th ed. — William Stallings | CPU, instruction execution, memory hierarchy, cache, interrupts, virtual memory |
| Go Standard Library & Go source code | API contracts, process launch, runtime scheduler, network poller |
| Linux man pages & Kernel documentation | Syscall semantics, procfs format, cgroup v2, namespaces |

Reference links:

- OSTEP: https://pages.cs.wisc.edu/~remzi/OSTEP/
- TLPI: https://man7.org/tlpi/
- Go Standard Library: https://pkg.go.dev/std
- Go `os/exec`: https://pkg.go.dev/os/exec
- Go runtime source: https://go.dev/src/runtime/
- Go race detector: https://go.dev/doc/articles/race_detector
- Linux man pages: https://man7.org/linux/man-pages/
- `proc_pid_stat(5)`: https://man7.org/linux/man-pages/man5/proc_pid_stat.5.html
- `proc_pid_status(5)`: https://man7.org/linux/man-pages/man5/proc_pid_status.5.html
- `epoll(7)`: https://man7.org/linux/man-pages/man7/epoll.7.html
- Cgroup v2: https://docs.kernel.org/admin-guide/cgroup-v2.html

## 10. Initial task — P1.1: First process experiment

Đây là điểm bắt đầu mặc định nếu repository chưa có code. Agent chỉ hướng dẫn task này trước; chưa tự tạo daemon, scheduler, supervisor hoặc toàn bộ repository architecture.

### Objective

Khởi chạy `sleep` từ Go, quan sát parent/child, chờ process kết thúc và kiểm tra exit behavior.

### Minimal reference code

Đây là ví dụ để học, không phải implementation hoàn chỉnh của Process Manager.

```go
package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	cmd := exec.Command("sleep", "10")

	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "start:", err)
		os.Exit(1)
	}

	fmt.Println("Parent PID:", os.Getpid())
	fmt.Println("Child PID:", cmd.Process.Pid)

	if err := cmd.Wait(); err != nil {
		fmt.Fprintln(os.Stderr, "wait:", err)
		os.Exit(1)
	}

	fmt.Println("Exit code:", cmd.ProcessState.ExitCode())
}
```

### Setup and observe

Nếu chưa có repository Go, tạo một thư mục project và khởi tạo `go.mod` bằng module path do người học chọn. Đặt ví dụ tại `experiments/process/main.go`. Nếu đã có repository thì tái sử dụng cấu trúc hiện hữu.

```bash
go version
uname -r
go build -o /tmp/lwm-process-demo ./experiments/process
/tmp/lwm-process-demo
```

Trong terminal khác, thay `12345` bằng PID thật của child vừa in ra:

```bash
ps -o pid,ppid,state,comm -p 12345
cat /proc/12345/status
pstree -p
```

Quan sát system calls (cần cài `strace` và quyền trace phù hợp):

```bash
strace -f -e trace=%process,%signal /tmp/lwm-process-demo
```

### Questions for the learner

1. `exec.Command()` đã tạo OS process chưa?
2. Khi `Start()` trả về, PID xuất hiện từ đâu? Parent và child liên hệ như thế nào?
3. `Wait()` đang chờ điều gì và vì sao cần gọi nó sau `Start()` thành công?
4. Trong trace, syscall nào liên quan đến tạo process, thực thi executable và chờ child? Tại sao không nên mặc định mọi phiên bản Go sử dụng cùng chuỗi syscall?
5. Sửa chương trình để xử lý executable không tồn tại. Sau đó thử một child trả exit code khác 0 và so sánh hai loại lỗi.

### Completion criteria

- [ ] Chạy được ví dụ và xác định parent/child PID thực tế.
- [ ] Giải thích được sự khác biệt giữa `Command`, `Start` và `Wait`.
- [ ] Quan sát được process lifecycle qua công cụ Linux.
- [ ] Phân biệt start failure với non-zero exit.
- [ ] Ghi lại kết quả và câu hỏi chưa rõ trước khi chuyển sang P1.2.

## 11. Initial project status

| Phase | Status |
|---|---|
| 1 — Process Management | Not started (P1.1 là task đề xuất đầu tiên) |
| 2 — CPU and Memory Monitoring | Not started |
| 3 — Concurrency and Synchronization | Not started |
| 4 — Workload Scheduling | Not started |
| 5 — Process Supervisor | Not started |
| 6 — IPC and Daemon | Not started |
| 7 — Resource Limitation and Isolation | Not started |

Bảng trên chỉ là trạng thái khởi tạo của đặc tả, không phải kết quả kiểm tra repository. Khi nhận project thực tế, agent phải đối chiếu source/test/ghi chú và cập nhật tiến độ theo bằng chứng.

**Nguyên tắc cuối cùng:** ưu tiên chiều sâu kiến thức hơn số lượng tính năng. Một module nhỏ mà người học có thể giải thích, trace, debug và benchmark có giá trị học tập cao hơn một hệ thống lớn được agent viết hộ mà người học không hiểu.
