# Ghi chú ý tưởng

Ý tưởng và quyết định về gameplay. Kiến trúc code nằm ở `docs/architecture.md`.

## Đã chốt

- Thế giới mở, vào ra tự do. Battle royale để sau, làm chế độ thứ hai.
- Chết rơi hết súng và đạn nhặt được, hồi sinh với revolver.
- Đứng yên trong bụi thì tàng hình hoàn toàn. Lộ khi bắn, khi chạy, hoặc khi địch đến sát.
- Đạn bay thật, không trúng tức thì. Server quyết định trúng hay không.

- Netcode làm trước gameplay. Mục tiêu: chơi vẫn ổn khi ping cao và rớt gói.
  - Transport: WebTransport (QUIC datagram), WebSocket dự phòng. Không dùng Cap'n Proto: đo thử thì to hơn protobuf, mà CPU không phải chỗ nghẽn.
  - Snapshot đóng gói theo bit, chỉ gửi phần khác với bản client đã xác nhận. Protobuf giữ cho tin ít gửi.
  - Lõi multiplayer là thư viện `netcode/`, không biết gì về game, để game khác dùng lại (cả theo lượt lẫn mô phỏng thế giới). License Apache-2.0, game vẫn AGPL.
  - Bù trễ khi bắn tối đa 150 ms. Ping cao hơn thì phải bắn đón phần còn lại, để người đang nấp không bị thiệt.

- Giữ Pixi (đã là WebGL/WebGPU). Chỉ đổi bộ vẽ nếu đo trên điện thoại yếu mà phần vẽ không giữ được 60 FPS.

## Vòng chơi

Vào ngay → súng lục yếu → phá thùng, săn quái lấy súng xịn → đụng người → chết rơi đồ → hồi sinh sau 3 giây.

Rủi ro lớn nhất của thế giới mở là vào mà không có ai, nên POC phải có sói: một người vẫn có gì để bắn.

## Netcode

- [x] 1. Bộ giả lập mạng và phép đo (`make bench-net`, `?net=bad`)
- [x] 2. Tách lớp transport, thêm WebTransport
- [x] 3. Gửi lặp input, bộ đệm tự co giãn, sửa sai mượt
- [x] 4. Snapshot theo bit + delta
- [ ] 5. Dự đoán bắn và bù trễ (làm cùng gameplay bắn)
- [ ] 6. Mất kết nối rồi vào lại đúng chỗ cũ (cần nhất cho game theo lượt và điện thoại)
- [ ] 7. Snapshot riêng cho từng người (cần cho trốn bụi)

## POC

- [ ] 1. Bản đồ, đá, va chạm
- [ ] 2. Bắn, máu, chết, hồi sinh (bất tử 2 giây)
- [ ] 3. Design system, menu, HUD, màn hình chết
- [ ] 4. Revolver, AK47, shotgun, AWP; vật phẩm (súng, đạn, máu); thùng; bia mộ. Tối đa 2 súng
- [ ] 5. Trốn bụi và tiếng động
- [ ] 6. Sói

## Ý tưởng

### Trong POC

- **Tiếng động là vũ khí.** Chạy qua bụi thì bụi rung, bắn thì lộ. Server không gửi vị trí người đang trốn, nên hack cũng không nhìn thấy.
- **Bia mộ giữ đồ.** Chết để lại bia mộ. Ai phá thì lấy đồ, kể cả chính chủ quay lại. Mỗi cái chết tạo ra một điểm tranh chấp.
- **Đạn nảy khỏi đá** (nếu kịp). Bắn dội góc, đá thành công cụ chứ không chỉ là vật cản.

### Công nghệ

- **Một bản luật game cho cả hai bên.** Viết bằng Go, biên dịch sang WASM bằng TinyGo, thay cho `move` viết hai lần. Thử nhỏ và đo trước khi làm đạn.
- **Shader riêng trên Pixi:** bụi rung, tầm nhìn bị đá che, chớp đầu nòng, sơn của clown.

### Sau POC

- **Sói săn kẻ đầu bảng.** Càng nhiều kill, sói càng tìm bạn và đầu bạn càng có giá. Tự cân bằng kẻ mạnh với người mới.
- **Súng sơn của clown.** Sát thương thấp, nhưng người dính sơn không trốn bụi được và để lại vệt chân. Khắc chế trò trốn bụi.
- Nhện, súng khác (Uzi, P90, RPK, RPG, Gatling), nhà có mái.
- Hiệu ứng cháy, độc, làm chậm.
- Tài khoản, chat, chế tạo, đói khát, cảm ứng mobile, âm thanh, battle royale.

## Giao diện

- Phong cách lấy từ sprite: viền đen dày, màu phẳng, đỏ caro làm màu nhấn trên nền xanh rừng.
- Menu một màn hình, chỉ có tên và nút Chơi, phía sau là trận đang diễn ra thật.
