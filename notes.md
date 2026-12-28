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

- **Khu rừng là một server production.** Đây là cái làm game khác các game bắn súng .io khác: ngôn ngữ lập trình là thú hoang, sự cố vận hành là sự kiện của map. Ý tưởng mới nên hỏi trước: nó có hợp thế giới này không?
- Người chơi thấy mình là tên cướp, thấy mọi người khác là cảnh sát.
- Đạn, súng cầm tay vẽ bằng code (nhìn từ trên xuống). HUD và đồ rơi dùng ảnh súng nhìn ngang.

## Vòng chơi

Vào ngay → súng lục yếu → phá thùng, săn quái lấy súng xịn → đụng người → chết rơi đồ → hồi sinh sau 3 giây.

Rủi ro lớn nhất của thế giới mở là vào mà không có ai, nên POC phải có daemon: một người vẫn có gì để bắn.

## Netcode

- [x] 1. Bộ giả lập mạng và phép đo (`make bench-net`, `?net=bad`)
- [x] 2. Tách lớp transport, thêm WebTransport
- [x] 3. Gửi lặp input, bộ đệm tự co giãn, sửa sai mượt
- [x] 4. Snapshot theo bit + delta
- [x] 5. Dự đoán bắn và bù trễ (làm cùng gameplay bắn)
- [x] 6. Mất kết nối rồi vào lại đúng chỗ cũ: server giữ chỗ 30 giây, trên đầu hiện "504 Gateway Timeout", quay lại thì "200 OK"
- [x] 7. Snapshot riêng cho từng người (cần cho trốn bụi)

## POC

- [x] 1. Bản đồ, đá, va chạm
- [x] 2. Bắn, máu, chết, hồi sinh (bất tử 2 giây)
- [x] 3. Design system, menu, HUD, màn hình chết
- [x] 4. Revolver, AK47, shotgun, AWP; vật phẩm (súng, đạn, máu); thùng; bia mộ. Tối đa 2 súng
- [x] 5. Trốn bụi và tiếng động
- [x] 6. Daemon (trước là sói; ảnh sói và nhện là của người khác nên đã bỏ)

## Ý tưởng

### Đã có trong game

- **Tiếng động là vũ khí.** Chạy qua bụi thì bụi rung, bắn thì lộ. Server không gửi vị trí người đang trốn, nên hack cũng không nhìn thấy.
- **Bia mộ giữ đồ.** Ai phá thì lấy, kể cả chính chủ. 30% có web crawler bên trong. Mộ có khắc chữ.
- **Đạn nảy khỏi đá**, và có thể quay về giết người bắn.
- **Thùng mọc chân.** 14% thùng khi bị bắn sẽ chạy mất. Bắt được thì có súng xịn.
- **Đội thùng.** Đứng yên thì mọi người thấy đúng một cái thùng. Không ai được server báo rằng đó là người.
- **Vương miện.** Ba mạng trong một đời thì thành kẻ bị truy nã, daemon biết ở đâu từ xa.
- **Hề** sơn mọi người: dính sơn thì không trốn bụi được, để lại vệt chân, màn hình cũng dính.
- **Ngôn ngữ lập trình.** Hạ con nào thì cài được runtime con đó, mỗi lúc một cái, đội trên đầu cho mọi người thấy:
  - Go: bắn trúng thì chẻ ba. Runtime: thả phân thân giống hệt mình (phím F).
  - Java: garbage collector, đi ăn hết đồ rơi. Runtime: cà phê, chạy nhanh hơn 22%.
  - Node: đi đâu rải thùng tới đó. Runtime: tự đặt thùng (phím F).
  - Rust: cua mượn súng rồi chạy. Runtime: giảm 35% sát thương.
  - Python: rắn. Runtime: bò trong bụi vẫn tàng hình.
  - PHP: giết rồi vẫn chưa chết. Runtime: thoát chết một lần.
- **Sự cố**, hơn một phút một lần: npm install (thùng có chân), daily stand-up (cả đội là hề), on call (daemon), deploy thứ Sáu (mưa rocket), Docker (ai cũng vào thùng), merge conflict (tráo chỗ mọi người).
- **SQL injection:** ai đặt tên có `DROP TABLE` thì cả map rơi hết súng. Mỗi server đúng một lần.
- **Kubernetes:** ba pod đi cùng nhau, hạ một con thì con khác dựng lại. Hạ cả ba mới có đồ.
- **Bug:** con bọ bám theo một người và bò trên màn hình họ. Người khác bắn hộ, hoặc tự canh lúc nó bay qua nòng súng. 30% lần sửa đẻ thêm hai con.
- **Stack Overflow:** cái bảng, đứng yên đọc 3 giây thì được súng, hoặc bị "closed as duplicate".
- **sudo:** 7 giây không ai làm gì được mình, và cả map thấy mình ở đâu.
- **Dark mode** và **garbage collection** (cả map đứng hình 2,5 giây, trừ ai cài Rust) là hai sự cố mới.
- **Nút Chơi** thỉnh thoảng bỏ chạy, một lần.
- **Luật do người chơi viết** (lấy ý từ Culling Game): 10 điểm đổi một luật, bấm L. Agent "Maintainer" viết luật, cho bot chơi thử một phút, tự sửa rồi mới merge.
  - Điểm: vào game có 10 (cả server có 16 suất, mỗi phút thêm một, để khỏi ai vào ra lấy điểm), giết người +5, giết quái +1. Tối đa 4 luật cùng lúc, mỗi luật sống 5 phút, luật cũ nhất bị thay.
  - Luật đổi được mọi con số, hình, tên, màn hình, và chạy được code: súng bắn ra gà, zombie lây, vịt khổng lồ, `alert(10)`.
  - Agent tải ảnh từ link, hoặc tìm ảnh tự do trên mạng. Tự vẽ ảnh thì cần proxy có quyền dùng model ảnh.
  - Giao diện chỉ hiện tên luật, bấm vào mới giải thích. Không có nút gỡ luật: luật tự hết hạn, bực thì ra luật khác đè lên.
  - Emoji hay dùng được vẽ riêng cho hợp game (58 hình, nét mực dày). Emoji khác vẫn chạy, được viền mực thêm.
  - Ba gợi ý bấm một cái là gửi, mỗi người một kiểu (nhắc tên mình, tên người vừa giết mình), 15 giây đổi một lần. Agent góp gợi ý dựa trên luật vừa ra.

### Chưa làm, đang gợi ý

- **Bỏ phiếu cho luật:** người khác góp điểm để luật được duyệt trước, hoặc sống lâu hơn.
- **Bot của server khi vắng người.** `make bots` đã có bot dùng thử; đưa vào server thì phòng không bao giờ trống. Cần quyết: có ghi rõ là bot không.

### Công nghệ

- [x] **Một bản luật game cho cả hai bên.** Viết bằng Go, biên dịch sang WASM bằng TinyGo.
- **Shader riêng trên Pixi:** bụi rung, tầm nhìn bị đá che, chớp đầu nòng, sơn của clown.

### Sau POC

- P90, RPK, nhà có mái (ảnh còn trong `assets/sprites`).
- Hiệu ứng cháy, độc, làm chậm.
- Tài khoản, chat, chế tạo, đói khát, cảm ứng mobile, battle royale.

## Giao diện

- Phong cách lấy từ sprite: viền đen dày, màu phẳng, đỏ caro làm màu nhấn trên nền xanh rừng.
- Menu một màn hình, chỉ có tên và nút Chơi, phía sau là trận đang diễn ra thật.
