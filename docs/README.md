# DevTool Documentation Index

Chào mừng bạn đến với trung tâm tài liệu kỹ thuật của dự án **DevTool**. Toàn bộ tài liệu trong thư mục này được xây dựng dựa trên nguyên tắc **Executable Truth** — mọi mô tả kiến trúc, công nghệ, API, và user flow đều phản ánh chính xác 100% mã nguồn thực tế của dự án và ngược lại.

---

## 📚 Danh Mục Tài Liệu

| Tài liệu | Mô tả nội dung |
|---|---|
| [architecture.md](./architecture.md) | Kiến trúc tổng thể Clean Architecture, nguyên tắc DIP, luồng dữ liệu giữa Wails v3, Service Interfaces, SQLite WAL và Goose migrations |
| [tech_stack.md](./tech_stack.md) | Chi tiết các công nghệ cốt lõi: Wails v3, Go 1.27, Vue 3.6 Vapor mode, Tailwind CSS v4, shadcn-vue, SQLite, sqlc, Goose v3, pnpm |
| [features.md](./features.md) | Danh mục chi tiết 5 phân hệ tính năng: Terminal Agents, DevOps Services, Domains & DNS, DSN Vault, VPS & Servers |
| [user_flow.md](./user_flow.md) | Luồng trải nghiệm người dùng, khung giao diện 3 cột, cơ chế đa tab kiểu trình duyệt, thanh Right Inspector và hệ thống Toast |
| [development_guide.md](./development_guide.md) | Hướng dẫn phát triển, thiết lập môi trường, quy trình build, codegen (`sqlc`, `wails3 bindings`), testing và Taskfile |

---

## 🎯 Nguyên Tắc Đồng Bộ Tài Liệu & Mã Nguồn (Code-Doc Parity)

1. **Không đoán mò (Zero-Hallucination):** Tên struct, interface, phương thức RPC, file migration, biến CSS theme, và lệnh terminal luôn được đối chiếu trực tiếp với file thực tế.
2. **Tính di động (Portability):** Tuyệt đối không sử dụng đường dẫn tuyệt đối máy tính cá nhân (`/home/...`, `C:\...`) hay URI `file://`. Mọi liên kết đều dùng đường dẫn tương đối POSIX (`./...`, `../...`).
3. **Cập nhật hai chiều:** Khi có thay đổi về kiến trúc hoặc thêm mới tính năng vào mã nguồn, tài liệu tại `docs/` và `AGENTS.md` bắt buộc phải được cập nhật đồng thời.
