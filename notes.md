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
- **"This forest uses cookies"** (sự cố): bánh quy rơi khắp nơi. Ăn thì đầy máu, đổi lại 12 giây ai cũng có mũi tên chỉ tới mình và không trốn bụi được. Luật cũng dùng được bánh quy.
- **Luật do người chơi viết** (lấy ý từ Culling Game): 100 điểm đổi một điều ước, bấm L. Giết người được 5 điểm và cướp một phần năm số điểm họ đang có, giết quái 1 điểm, vào game bắt đầu từ 0. Ai đủ điểm ước thì cả map được báo và có mũi tên chỉ tới, cho tới khi họ ước xong hoặc bị cướp bớt. Một trận chỉ khoảng 2 đến 3 luật nên mỗi luật phải ra trò.
  - Gợi ý chỉ điền vào ô chữ, không gửi luôn. Phải giữ nút "Hold to sign" hơn một giây mới ký được.
  - Agent "Maintainer" đóng vai quản trò: nghĩ ý chính, tự vẽ hình (SVG, đúng nét mực của game), viết luật, cho bot chơi thử rồi chỉnh. Điều ước mơ hồ ("làm như Minecraft") thì nó tự chọn phần cốt lõi rồi làm cho kỹ.
  - Luật ra thì cả thế giới đứng hình: mất màu, mực khép lại, chữ hiện từng từ theo nhịp đọc (luật dài thì đứng lâu hơn, khoảng 15 đến 30 giây), có số luật, tên, nội dung, ai ước, đóng dấu "In force". Luật cũ hiện phía trên, luật bị thay thì gạch đi.
  - Lời bình của Maintainer hiện ở góc phải sau khi màn mực mở ra. Ai đang ở menu thì không bị chặn, ai đang gõ dở điều ước thì chữ vẫn còn.
  - Hết 8 phút mà chưa xong thì lấy bản gần nhất đã qua thử, để 100 điểm không mất trắng.
  - Đã thử thật: Minecraft, Mario Kart (đua ba vòng, có vỏ rùa), Liên Minh (đường giữa, trụ, bốn tướng), battle royale (chảo, bo, người chết thành mây bão), dating sim, bất tử (trái tim nằm ngoài người, bắn vỡ là chết được).
  - Luật thấy được bụi, đá, thùng và đồ rơi thật trên map, đẩy được chúng, và dựng được mũi tên chỉ đường ở mép màn hình (cờ, khung thành, trùm). Maintainer có `print` để tự kiểm tra luật khi thử.
  - Mỗi luật có một dòng tình trạng riêng cho từng người ngay dưới tên luật (tỉ số, số khối đang mang, còn bao nhiêu giây), để khỏi treo chữ trên đầu nhân vật.
  - Luật hết hạn thì có bia mộ trong rừng, khắc tên luật và "git blame: <người ước>". Bên dưới có ba món đồ.
  - Đạn boomerang (`returns`) bay ra rồi quay về đúng chỗ ném. Đạn do luật bắn thay cho mình thì chính mình cũng thấy. Luật không được làm đau ai bằng thứ họ không thấy trước, nhất là bằng đạn của chính họ.
  - Tối đa 3 luật cùng lúc, mỗi luật 20 phút. Không có nút gỡ. Ước để sửa luật của chính mình thì thay luật cũ, không chồng thêm.
  - Giao diện ghi số luật thay cho emoji. Emoji hay dùng trong thế giới được vẽ riêng (59 hình), emoji khác được viền mực.
  - Để thử cho nhanh: chạy server với `-points 300`.

- [x] **Bot của server khi vắng người** (`-bots 6`, mặc định tắt). Tên là các tiến trình chạy trên server (cron, nginx, zombie process, left-pad...) nên ai cũng hiểu là máy, không giả làm người. Không để dành điểm, giết chỉ được 1 điểm. Có người vào thì bot chết xong sẽ rời đi.

- [x] **Bot biết đánh cận chiến:** cầm vuốt, kiếm thì áp sát thay vì giữ khoảng cách, không đứng mãi trên món đồ không nhặt được, thỉnh thoảng chạy tới chỗ có mũi tên chỉ. Quái không còn đứng chồng lên nhau.

- [x] **Trận có giới hạn người** (`-players 40`, tính cả người đang xem). Đầy thì hiện "503 Forest Unavailable" và tự vào khi có chỗ. Người vừa rớt mạng vẫn về được chỗ cũ.

- [x] **Luật ngắn và nhanh:** một câu tối đa 60 chữ cái, thêm nhiều nhất hai dòng. Agent viết luật và hình trong một file, nộp một lần (khoảng 15 giây thay vì 2 phút); điều ước mơ hồ hoặc lớn thì agent tự xin thêm thời gian, dùng model mạnh hơn và thử vài vòng, chữ chạy xong trong khoảng 7 giây.
- [x] **Dừng thời gian (`stop_time`):** cả rừng mất màu và đứng yên, chỉ người dùng chiêu đi lại được. Đạn bắn ra lúc đó treo trước mặt mục tiêu, thời gian chạy lại thì bay tới cùng lúc. Tối đa 8 giây, nghỉ ít nhất 3 giây.

- [x] **Chat** (Enter): cả map đọc được ở góc trái, và hiện bong bóng trên đầu người nói nếu đang thấy họ. Người chết vẫn nói được. Đang trốn thì chỉ lộ là mình có mặt, không lộ chỗ. Spam thì câu tiếp theo biến thành "429 Too Many Requests" rồi bị câm 5 giây.

- [x] **Bot giống người:** mỗi con một tính (giỏi, gan, thích núp, ham đồ, khoái cà khịa). Mất một nhịp mới nhận ra địch, chuột vẩy quá đà rồi mới chỉnh lại, bắn từng loạt, chạy ngang, né đạn, yếu máu thì chạy tìm máu, núp bụi, đứng chơi, quay lại chỗ vừa mất dấu. Ai giết nó thì nó thù.
- [x] **Bot đọc chat:** chửi nó thì nó săn mình, giết xong quay lại cà khịa. Xin hoà thì có thể nó tha và đi chung. Đứng im lúc gõ. Dùng model của Maintainer, không có thì phản xạ theo vài từ khoá. Giọng phải cụt lủn như người chơi thật: không punchline, không chơi chữ.
- [x] **Bot nhớ người chơi:** tự ghi vài dòng về từng người (chửi nó, hứa rồi phản...), nhớ ai giết ai mấy lần, thù thì gặp lại trong 24 giờ vẫn thù. Lưu ra file nên restart server vẫn nhớ. Nhận người theo tên, vì chưa có tài khoản.
- [x] **Luật chỉ đạo được bot (`on_bot`):** luật nói người chơi giỏi sẽ làm gì lúc này (săn, chạy, tới đâu, đứng yên, bấm phím), có thêm `bot_skill`, `bot_nerve`, `p.bot`. Chạy thử luật cũng dùng đúng bot này.

- [x] **Hiện ping** cạnh "Most wanted": vàng từ 80 ms, đỏ từ 150 ms (từ đó server không bù trễ nữa).

### Chưa làm, đang gợi ý

- **Bỏ phiếu cho luật:** người khác góp điểm để luật được duyệt trước, hoặc sống lâu hơn.

- **Luật nghe được chat** (`on_say`): ví dụ "ai nói chữ lag thì nổ", hoặc hô thần chú để dùng chiêu.

### Công nghệ

- [x] **Một bản luật game cho cả hai bên.** Viết bằng Go, biên dịch sang WASM bằng TinyGo.
- **Shader riêng trên Pixi:** bụi rung, tầm nhìn bị đá che, chớp đầu nòng, sơn của clown.

### Sau POC

- P90, RPK, nhà có mái (ảnh còn trong `assets/sprites`).
- Hiệu ứng cháy, độc, làm chậm.
- Tài khoản, chế tạo, đói khát, cảm ứng mobile, battle royale.

## Giao diện

- Phong cách lấy từ sprite: viền đen dày, màu phẳng, đỏ caro làm màu nhấn trên nền xanh rừng.
- Menu một màn hình, chỉ có tên và nút Chơi, phía sau là trận đang diễn ra thật.
