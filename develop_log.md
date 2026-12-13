## 梳理
### 登录返回的数据为：
```json
{
  "ok" : true,
  "access_token" : "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOjUwODY3NCwiZW1haWwiOiJkYW5uaWV6aGFuZ0BiYm9vb29ray5vbmxpbmUiLCJzY29wZSI6ImFjY2VzcyIsImp0aSI6ImZhMzU3MTczLWQ5ODUtNGYxNi1iYzdmLWY2ODhjYTAxYjgwZCIsImlhdCI6MTc5NjkyMjY3NCwiZXhwIjoxNzk5NTE0Njc0fQ.ha7_39_CT_CXlD8b9ILclOPY1L_jnHxrm6Rft5zTs0Q",
  "user" : {
    "id" : 508674,
    "username" : "danniezhang",
    "email" : "danniezhang@bbooookk.online"
  }
}
```
会这是一个cookies：
```html
efr_session=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOjUwODY3NCwiZW1haWwiOiJkYW5uaWV6aGFuZ0BiYm9vb29ray5vbmxpbmUiLCJzY29wZSI6ImFjY2VzcyIsImp0aSI6ImZhMzU3MTczLWQ5ODUtNGYxNi1iYzdmLWY2ODhjYTAxYjgwZCIsImlhdCI6MTc5NjkyMjY3NCwiZXhwIjoxNzk5NTE0Njc0fQ.ha7_39_CT_CXlD8b9ILclOPY1L_jnHxrm6Rft5zTs0Q; Path=/; Max-Age=2592000; HttpOnly; Secure; SameSite=Lax
```
其实就是和access_token一样，也就是说，cookies中的efr_session和登录返回的access_token是一个东西

### 提交表单
理论上来说，前置流程都可以忽略，直接就curl最终的submit接口就行
- 根据梳理，提交的数据大概为
```json
{
  "event_id": 真实活动ID,
  "round_id": 9,
  "input_first_name": "FIRST_NAME",
  "input_last_name": "LAST_NAME",
  "phone": "PHONE",
  "identity_type_id": 1,
  "identity_value": "IDENTITY",
  "captcha_token": "FRESH_TURNSTILE_TOKEN",
  "answers": [
    {
      "question_id": 123,
      "choice_id": 456,
      "answer_text": ""
    }
  ]
}
```
所以，需要前置获取相关活动的id啥的，从接口：https://register.gmm-tv.com/api/events/event/jasper-temptation-concert 获取，需要携带的cookies为：
```json
cf_clearance
efr_session
```
返回结果为：
```json
{
    "data": {
        "id": 5,
        "event_type_id": 2,
        "status": "open",
        "event_title_th": "Registration for Purchasing GMMTV OFFICIAL MERCHANDISE On-site at JASP.ER TEMPTATION CONCERT",
        "event_title_en": "Registration for Purchasing GMMTV OFFICIAL MERCHANDISE On-site at JASP.ER TEMPTATION CONCERT",
        "event_subtitle_th": "Registration for Purchasing GMMTV OFFICIAL MERCHANDISE On-site at JASP.ER TEMPTATION CONCERT",
        "event_subtitle_en": "",
        "register_start_label": "14 DEC 26 12:00",
        "register_end_label": "15 DEC 26 12:00",
        "venue": "IMPACT Arena, Muang Thong Thani",
        "is_require_name": true,
        "is_require_id": true,
        "is_require_phone": true,
        "is_require_email": false,
        "is_require_ticket_ref": true,
        "banner_url": "https://cdn-frg.gmm-tv.com/form-registration/event/45122e78-6f19-4e73-a21a-6ee1e8ddbd86.jpg",
        "promote_attachment_urls": [],
        "event_detail_th": "\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eเพื่อความเป็นระเบียบเรียบร้อยในการเข้าซื้อสินค้า GMMTV OFFICIAL MERCHANDISE ในงาน\u003c/span\u003e\u003cspan\u003e JASP.ER TEMPTATION CONCERT \u003c/span\u003e\u003cspan\u003eในวันที่ 18 - 20 ธันวาคม 2569\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eสำหรับผู้ถือบัตรเข้างาน\u003c/span\u003e\u003cspan\u003e\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eบริษัทฯ\u003c/span\u003e\u003cspan\u003e จะเปิดลงทะเบียนสิทธิ์สำหรับ 300 คิวแรกของการเข้าซื้อสินค้า โดยเปิดลงทะเบียนสำหรับผู้ถือบัตรเข้าชม \u003c/span\u003e\u003cspan\u003eJASP.ER TEMPTATION CONCERT \u003c/span\u003e\u003cspan\u003eในวันที่ \u003c/span\u003e\u003cspan\u003e14 ธันวาคม 2569 เวลา 12:00 น. ทางเว็บไซต์ :\u003c/span\u003e\u003ca href=\"http://register.gmm-tv.com\"\u003e\u003cspan\u003e \u003c/span\u003e\u003c/a\u003e\u003ca href=\"http://register.gmm-tv.com\"\u003e\u003cspan\u003eregister.gmm-tv.com\u003c/span\u003e\u003c/a\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eผู้ถือบัตรเข้างานทุกวันสามารถลงทะเบียนเพื่อเข้าซื้อสินค้าได้ โดยไม่จำกัดวัน และจำนวนวันการเข้าซื้อสินค้า (ตัวอย่างเช่น ผู้ถือบัตรวันที่ 18 ธันวาคม สามารถลงทะเบียนเพื่อเข้าซื้อสินค้า ในวันที่ 18 ธันวาคม 19 ธันวาคม และ 20 ธันวาคม ได้)\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eการลงทะเบียนจะต้องใช้ข้อมูลจากบัตรเข้างาน (REF NO.) เท่านั้น โดยจะให้สิทธิ์ตามลำดับการลงทะเบียน กรณีผู้ที่มีรายชื่อใน 300 ลำดับแรก กรอกข้อมูลไม่ครบตามเงื่อนไข หรือตรวจพบการลงทะเบียนซ้ำ จะทำการตัดสิทธิ์และเลื่อนรายชื่อลำดับถัดไปขึ้นมาแทน\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eบริษัทฯ จะประกาศรายชื่อผู้ได้รับสิทธิ์ 300 คิวแรก ในวันที่ \u003c/span\u003e\u003cspan\u003e15 ธันวาคม 2569 เวลา 13:00 น. ทางเว็บไซต์ :\u003c/span\u003e\u003ca href=\"http://register.gmm-tv.com\"\u003e\u003cspan\u003e \u003c/span\u003e\u003cspan\u003eregister.gmm-tv.com\u003c/span\u003e\u003c/a\u003e\u003cspan\u003e\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eการจัดลำดับคิวยึดลำดับจากการประกาศผล : ผลการตัดสินของบริษัทฯ ถือเป็นที่สิ้นสุด ทางบริษัทฯ ขอสงวนสิทธิ์ในการเปลี่ยนแปลงเงื่อนไข โดยไม่จำเป็นต้องแจ้งให้ทราบล่วงหน้า\u003cbr\u003eการยืนยันตัวตนสำหรับผู้ได้รับสิทธิ์ 300 คิวแรก : ผู้ที่ได้รับสิทธิ์จะต้องมายืนยันตัวในวันที่ลงทะเบียนไว้ ณ ทางเข้าด้านหน้า ณ ทางเข้าด้านหน้า \u003c/span\u003e\u003cspan\u003eอิมแพ็ค อารีน่า เมืองทองธานี\u003c/span\u003e\u003cspan\u003e \u003c/span\u003e\u003cspan\u003eเวลา 07:00 – 07:45 น.\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eโดยจะต้องแสดง :\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u0026nbsp;\u003c/span\u003e\u003cspan\u003e- บัตรเข้างานตัวจริงเท่านั้น (บัตรแข็งเท่านั้น ไม่รับภาพถ่าย Screenshot อีเมล หรือใบยืนยันคำสั่งซื้อในทุกกรณี) สามารถทำการแลกบัตรเข้างาน ภายในวันที่ 11 \u003c/span\u003e\u003cspan\u003eธันวาคม\u003c/span\u003e\u003cspan\u003e 2569 ณ จุดจำหน่ายของไทยทิคเก็ตเมเจอร์ (11 สาขาหลัก ตรวจสอบสาขาได้ที่ https://corporate.thaiticketmajor.com/outlet-location.php ) กรณีท่านทำการแลกบัตรไม่ทันสามารถแลกบัตรได้ที่บูธไทยทิคเก็ตเมเจอร์บริเวณหน้างานแต่จะสามารถแลกบัตรได้วันต่อวันเท่านั้น (บัตรรอบการแสดง 18 ธันวามคม แลกบัตรได้เฉพาะวันที่ 18 ธันวาคม บัตรรอบการแสดง 19 ธันวาคม แลกบัตรได้เฉพาะวันที่ 19 ธันวาคม และบัตรรอบการแสดง 20 ธันวาคม แลกบัตรได้เฉพาะวันที่ 20 ธันวาคม ) เวลา 08:00 - 19:30 น.\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u0026nbsp;- บัตรประชาชนหรือพาสปอร์ตตัวจริงที่ตรงกับชื่อที่ลงทะเบียนไว้ (ไม่รับการแสดงบัตรผ่านภาพถ่าย Screenshot หรืออีเมลในทุกกรณี) บริษัทฯ ขอสงวนสิทธิ์ สำหรับผู้ที่ลงทะเบียนเท่านั้น ไม่สามารถโอนสิทธิ์หรือเปลี่ยนชื่อผู้ใช้สิทธิ์ได้\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eทั้งนี้ หากผู้ได้รับสิทธิ์เดินทางมาถึงหลังเวลาที่บูธจำหน่ายสินค้าเปิดให้บริการแล้ว บริษัทฯ ขอสงวนสิทธิ์ให้เข้าต่อคิวตามลำดับแถวปัจจุบัน และไม่สามารถกลับเข้าสู่ลำดับคิวเดิมได้\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eสำหรับผู้ถือบัตรเข้างานทั่วไป\u003c/span\u003e\u003cspan\u003e \u003c/span\u003e\u003cspan\u003e: ผู้ถือบัตรเข้างานที่ไม่ได้อยู่ในสิทธิ์ 300 คิวแรก\u003c/span\u003e\u003cspan\u003e สามารถรับบัตรคิวเพื่อเข้าซื้อสินค้าได้ตั้งแต่เวลา 09:00 – 12:00 น. โดยจะได้รับบัตรคิวลำดับที่ 301 เป็นต้นไป\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eสำหรับลูกค้าทั่วไป (ทั้งมีบัตรและไม่มีบัตรคอนเสิร์ต)\u003c/span\u003e\u003cspan\u003e : สามารถต่อคิวเข้าซื้อสินค้าได้ตามปกติ ตั้งแต่เวลา 12:00 น. เป็นต้นไป\u003cbr\u003eสำหรับผู้ถือบัตรราคา 6,900 บาท / 5,900 บาท และ 5,500 บาท ที่ได้รับสิทธิ์เข้าซื้อสินค้า Special Lane\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u0026nbsp;- บัตรเข้างาน \u003c/span\u003e\u003cspan\u003e6,900 บาท / 5,900 บาท และ 5,500 บาท \u003c/span\u003e\u003cspan\u003eจะสามารถเข้าซื้อสินค้าได้เฉพาะวันนั้น ๆ (บัตรวันที่ 18 ธันวาคม จะสามารถเข้าซื้อสินค้าในแถว Special Lane ได้เฉพาะวันที่ 18 ธันวาคม เท่านั้น บัตรวันที่ 19 ธันวาคม จะสามารถเข้าซื้อสินค้าในแถว Special Lane ได้เฉพาะวันที่ 19 ธันวาคม เท่านั้น และบัตรวันที่ 20 ธันวาคม จะสามารถเข้าซื้อสินค้าในแถว Special Lane ได้เฉพาะวันที่ 20 ธันวาคม เท่านั้น )\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e- ในการเข้าซื้อสินค้า แสดงบัตรเข้างานตัวจริงเท่านั้น\u0026nbsp; (บัตรแข็งเท่านั้น ไม่รับภาพถ่าย Screenshot อีเมล หรือใบยืนยันคำสั่งซื้อในทุกกรณี)\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u0026nbsp;\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e- กรณีท่านต้องการซื้อสินค้าในวันอื่น ๆ ที่ไม่ตรงกับวันที่ท่านได้รับสิทธิ์ สามารถลงทะเบียนล่วงหน้า หรือรับบัตรคิวเข้าซื้อสินค้าสำหรับผู้ถือบัตรเข้างานทั่วไปได้ตามปกติ\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u0026nbsp;\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eผลการตัดสินของบริษัทฯ ถือเป็นที่สิ้นสุด ทางบริษัทฯ ขอสงวนสิทธิ์ในการเปลี่ยนแปลงเงื่อนไข โดยไม่จำเป็นต้องแจ้งให้ทราบล่วงหน้า และหากตรวจพบการกระทำ\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eที่ขัดต่อเงื่อนไขหรือกฎระเบียบของบริษัทฯ คำตัดสินของบริษัทฯ ถือเป็นที่สิ้นสุด\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u0026nbsp;\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eบริษัทฯ ไม่รับรองการจองพื้นที่ การจัดลำดับคิว หรือการแจกบัตรคิวในรูปแบบใด ๆ ที่ไม่ได้ดำเนินการโดยบริษัทฯ อย่างเป็นทางการ และขอความร่วมมือทุกท่าน\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eงดการจองพื้นที่ล่วงหน้า การฝากคิว หรือการกระทำใด ๆ ที่อาจก่อให้เกิดความไม่เป็นระเบียบภายในพื้นที่งาน เพื่อให้การเข้าซื้อสินค้าเป็นไปอย่างเรียบร้อยและเป็นธรรม\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eกับผู้เข้าร่วมงานทุกท่าน\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eขอขอบคุณสำหรับความร่วมมือด้วยดีจากทุกท่าน\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cbr\u003e",
        "event_detail_en": "\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eTo ensure orderly access to GMMTV OFFICIAL MERCHANDISE at \u003c/span\u003e\u003cspan\u003e\u0026nbsp;JASP.ER TEMPTATION CONCERT\u003c/span\u003e\u003cspan\u003e on December\u0026nbsp; 18 - 20, 2026\u003cbr\u003eFor Event Ticket Holders\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eThe Company will open registration for the first 300 merchandise purchase queue slots for \u003c/span\u003e\u003cspan\u003eJASP.ER TEMPTATION CONCERT ticket holders \u003c/span\u003e\u003cspan\u003eon \u003c/span\u003e\u003cspan\u003eDecember 14, 2026, at 12:00 PM via the website:\u003c/span\u003e\u003ca href=\"http://register.gmm-tv.com\"\u003e\u003cspan\u003e \u003c/span\u003e\u003c/a\u003e\u003ca href=\"http://register.gmm-tv.com\"\u003e\u003cspan\u003eregister.gmm-tv.com\u003c/span\u003e\u003c/a\u003e\u003cbr\u003e\u003cspan\u003eTicket holders for any concert day may register to purchase merchandise without restrictions on which day or how many days they purchase. (For example, a ticket holder for December 18 may register to purchase merchandise on December 18, December 19 and December 20 as well.)\u0026nbsp;\u003cbr\u003eRegistration requires the reference number (REF NO.) on the event ticket only. Slots will be allocated on a first-come, first-served basis according to the order of registration. If any of the first 300 registrants provide incomplete information, fail to meet the registration requirements, or are found to have submitted duplicate registrations, they will be disqualified, and their slots will be allocated to the next eligible registrants in order.\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eThe Company will announce the names of those allocated the first 300 queue slots on \u003c/span\u003e\u003cspan\u003eDecember 15, 2026, at 1:00 PM via the website:\u003c/span\u003e\u003ca href=\"http://register.gmm-tv.com\"\u003e\u003cspan\u003e \u003c/span\u003e\u003c/a\u003e\u003ca href=\"http://register.gmm-tv.com\"\u003e\u003cspan\u003eregister.gmm-tv.com\u003c/span\u003e\u003c/a\u003e\u003cbr\u003e\u003cspan\u003eQueue positions will follow the order in the results announcement. The Company’s decision is final. The Company reserves the right to change the terms and conditions without prior notice.\u003cbr\u003eVerification for the First 300 Eligible Registrants : Eligible registrants must check in to verify their eligibility for their registered purchase day at the front entrance, \u003c/span\u003e\u003cspan\u003eIMPACT Arena, Muang Thong Thani\u003c/span\u003e\u003cspan\u003e, between 7:00 – 7:45 AM.\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eThe following must be presented:\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e-Original event ticket only (physical ticket card only; photographs, screenshots, emails, or order confirmations will not be accepted under any circumstances). Physical event tickets may be collected until \u003c/span\u003e\u003cspan\u003eDecember 11\u003c/span\u003e\u003cspan\u003e, 2026, at ThaiTicketMajor outlets (11 main branches; check locations at \u003c/span\u003e\u003cspan\u003ehttps://corporate.thaiticketmajor.com/outlet-location.php\u003c/span\u003e\u003cspan\u003e). If you are unable to collect your ticket by this date, you may collect it at the ThaiTicketMajor booth at the venue. On-site ticket collection is available only for that day’s event, from 8:00 AM – 7:30 PM.\u003cbr\u003e- Original ID card or passport matching the registered name (Photos, screenshots, or emails will not be accepted under any circumstances).\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eThe company reserves the right to eligible registrants only. This registration is non-transferable and the registered name cannot be changed.\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003ePlease note that if an eligible registrant arrives after the merchandise booth has opened, the company reserves the right to have them join the current queue and their original queue position will be cancelled.\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eFor General Ticket Holders :\u003c/span\u003e\u003cspan\u003e Ticket holders who are not among the first 300 eligible registrants may collect a walk-in queue number for merchandise purchases from 9:00 AM – 12:00 PM. The queue starts from 301 onwards.\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eFor General Customers (with or without a concert ticket) : \u003c/span\u003e\u003cspan\u003eGeneral customers may queue for merchandise purchases as normal from 12:00 PM onwards.\u003cbr\u003eFor ticket holders with 6,900 / 5,900 and 5,500 THB tickets who are eligible for the Special Lane\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e- Tickets priced at \u003c/span\u003e\u003cspan\u003e6,900 / 5,900 and 5,500 \u003c/span\u003e\u003cspan\u003eTHB are valid for merchandise purchases on their respective show day only. (December 18 tickets are eligible for the Special Lane on December 18\u0026nbsp; only; December 19\u0026nbsp; tickets are eligible for the Special Lane on December 19 and December 20\u0026nbsp; tickets are eligible for the Special Lane on December 20 only)\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e- To enter the Special Lane, a physical concert ticket must be presented (Hard plastic card only — photos, screenshots, emails, or purchase\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003econfirmations will not be accepted under any circumstances).\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e- If you wish to purchase merchandise on a day other than your eligible day, you may register in advance or collect a walk-in queue number\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eas a general ticket holder.\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eThe company's decision is final. The company reserves the right to change the terms and conditions without prior notice. In the event that any violation of the company's terms or regulations are found, the company's decision shall be final.\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003ePlease be informed that the company does not recognize any form of spot reservations, self-queue organizing, or queue number distribution that is not officially conducted by the company. We kindly ask for everyone's cooperation to refrain from reserving spots in advance, holding queue positions on behalf of others, or any actions that may cause disorder within the event area, in order to ensure a smooth and fair purchasing\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eexperience for everyone.\u0026nbsp;\u003cbr\u003e\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eWe appreciate everyone's kind cooperation.\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cbr\u003e\u003cbr\u003e\u003cbr\u003e",
        "event_condition_th": "\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eเพื่อความเป็นระเบียบเรียบร้อยในการเข้าซื้อสินค้า GMMTV OFFICIAL MERCHANDISE ในงาน\u003c/span\u003e\u003cspan\u003e JASP.ER TEMPTATION CONCERT \u003c/span\u003e\u003cspan\u003eในวันที่ 18 - 20 ธันวาคม 2569\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eสำหรับผู้ถือบัตรเข้างาน\u003c/span\u003e\u003cspan\u003e\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eบริษัทฯ\u003c/span\u003e\u003cspan\u003e จะเปิดลงทะเบียนสิทธิ์สำหรับ 300 คิวแรกของการเข้าซื้อสินค้า โดยเปิดลงทะเบียนสำหรับผู้ถือบัตรเข้าชม \u003c/span\u003e\u003cspan\u003eJASP.ER TEMPTATION CONCERT \u003c/span\u003e\u003cspan\u003eในวันที่ \u003c/span\u003e\u003cspan\u003e14 ธันวาคม 2569 เวลา 12:00 น. ทางเว็บไซต์ :\u003c/span\u003e\u003ca href=\"http://register.gmm-tv.com\"\u003e\u003cspan\u003e \u003c/span\u003e\u003c/a\u003e\u003ca href=\"http://register.gmm-tv.com\"\u003e\u003cspan\u003eregister.gmm-tv.com\u003c/span\u003e\u003c/a\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eผู้ถือบัตรเข้างานทุกวันสามารถลงทะเบียนเพื่อเข้าซื้อสินค้าได้ โดยไม่จำกัดวัน และจำนวนวันการเข้าซื้อสินค้า (ตัวอย่างเช่น ผู้ถือบัตรวันที่ 18 ธันวาคม สามารถลงทะเบียนเพื่อเข้าซื้อสินค้า ในวันที่ 18 ธันวาคม 19 ธันวาคม และ 20 ธันวาคม ได้)\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eการลงทะเบียนจะต้องใช้ข้อมูลจากบัตรเข้างาน (REF NO.) เท่านั้น โดยจะให้สิทธิ์ตามลำดับการลงทะเบียน กรณีผู้ที่มีรายชื่อใน 300 ลำดับแรก กรอกข้อมูลไม่ครบตามเงื่อนไข หรือตรวจพบการลงทะเบียนซ้ำ จะทำการตัดสิทธิ์และเลื่อนรายชื่อลำดับถัดไปขึ้นมาแทน\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eบริษัทฯ จะประกาศรายชื่อผู้ได้รับสิทธิ์ 300 คิวแรก ในวันที่ \u003c/span\u003e\u003cspan\u003e15 ธันวาคม 2569 เวลา 13:00 น. ทางเว็บไซต์ :\u003c/span\u003e\u003ca href=\"http://register.gmm-tv.com\"\u003e\u003cspan\u003e \u003c/span\u003e\u003cspan\u003eregister.gmm-tv.com\u003c/span\u003e\u003c/a\u003e\u003cspan\u003e\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eการจัดลำดับคิวยึดลำดับจากการประกาศผล : ผลการตัดสินของบริษัทฯ ถือเป็นที่สิ้นสุด ทางบริษัทฯ ขอสงวนสิทธิ์ในการเปลี่ยนแปลงเงื่อนไข โดยไม่จำเป็นต้องแจ้งให้ทราบล่วงหน้า\u003cbr\u003eการยืนยันตัวตนสำหรับผู้ได้รับสิทธิ์ 300 คิวแรก : ผู้ที่ได้รับสิทธิ์จะต้องมายืนยันตัวในวันที่ลงทะเบียนไว้ ณ ทางเข้าด้านหน้า ณ ทางเข้าด้านหน้า \u003c/span\u003e\u003cspan\u003eอิมแพ็ค อารีน่า เมืองทองธานี\u003c/span\u003e\u003cspan\u003e \u003c/span\u003e\u003cspan\u003eเวลา 07:00 – 07:45 น.\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eโดยจะต้องแสดง :\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u0026nbsp;\u003c/span\u003e\u003cspan\u003e- บัตรเข้างานตัวจริงเท่านั้น (บัตรแข็งเท่านั้น ไม่รับภาพถ่าย Screenshot อีเมล หรือใบยืนยันคำสั่งซื้อในทุกกรณี) สามารถทำการแลกบัตรเข้างาน ภายในวันที่ 11 \u003c/span\u003e\u003cspan\u003eธันวาคม\u003c/span\u003e\u003cspan\u003e 2569 ณ จุดจำหน่ายของไทยทิคเก็ตเมเจอร์ (11 สาขาหลัก ตรวจสอบสาขาได้ที่ https://corporate.thaiticketmajor.com/outlet-location.php ) กรณีท่านทำการแลกบัตรไม่ทันสามารถแลกบัตรได้ที่บูธไทยทิคเก็ตเมเจอร์บริเวณหน้างานแต่จะสามารถแลกบัตรได้วันต่อวันเท่านั้น (บัตรรอบการแสดง 18 ธันวามคม แลกบัตรได้เฉพาะวันที่ 18 ธันวาคม บัตรรอบการแสดง 19 ธันวาคม แลกบัตรได้เฉพาะวันที่ 19 ธันวาคม และบัตรรอบการแสดง 20 ธันวาคม แลกบัตรได้เฉพาะวันที่ 20 ธันวาคม ) เวลา 08:00 - 19:30 น.\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u0026nbsp;- บัตรประชาชนหรือพาสปอร์ตตัวจริงที่ตรงกับชื่อที่ลงทะเบียนไว้ (ไม่รับการแสดงบัตรผ่านภาพถ่าย Screenshot หรืออีเมลในทุกกรณี) บริษัทฯ ขอสงวนสิทธิ์ สำหรับผู้ที่ลงทะเบียนเท่านั้น ไม่สามารถโอนสิทธิ์หรือเปลี่ยนชื่อผู้ใช้สิทธิ์ได้\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eทั้งนี้ หากผู้ได้รับสิทธิ์เดินทางมาถึงหลังเวลาที่บูธจำหน่ายสินค้าเปิดให้บริการแล้ว บริษัทฯ ขอสงวนสิทธิ์ให้เข้าต่อคิวตามลำดับแถวปัจจุบัน และไม่สามารถกลับเข้าสู่ลำดับคิวเดิมได้\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eสำหรับผู้ถือบัตรเข้างานทั่วไป\u003c/span\u003e\u003cspan\u003e \u003c/span\u003e\u003cspan\u003e: ผู้ถือบัตรเข้างานที่ไม่ได้อยู่ในสิทธิ์ 300 คิวแรก\u003c/span\u003e\u003cspan\u003e สามารถรับบัตรคิวเพื่อเข้าซื้อสินค้าได้ตั้งแต่เวลา 09:00 – 12:00 น. โดยจะได้รับบัตรคิวลำดับที่ 301 เป็นต้นไป\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eสำหรับลูกค้าทั่วไป (ทั้งมีบัตรและไม่มีบัตรคอนเสิร์ต)\u003c/span\u003e\u003cspan\u003e : สามารถต่อคิวเข้าซื้อสินค้าได้ตามปกติ ตั้งแต่เวลา 12:00 น. เป็นต้นไป\u003cbr\u003eสำหรับผู้ถือบัตรราคา 6,900 บาท / 5,900 บาท และ 5,500 บาท ที่ได้รับสิทธิ์เข้าซื้อสินค้า Special Lane\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u0026nbsp;- บัตรเข้างาน \u003c/span\u003e\u003cspan\u003e6,900 บาท / 5,900 บาท และ 5,500 บาท \u003c/span\u003e\u003cspan\u003eจะสามารถเข้าซื้อสินค้าได้เฉพาะวันนั้น ๆ (บัตรวันที่ 18 ธันวาคม จะสามารถเข้าซื้อสินค้าในแถว Special Lane ได้เฉพาะวันที่ 18 ธันวาคม เท่านั้น บัตรวันที่ 19 ธันวาคม จะสามารถเข้าซื้อสินค้าในแถว Special Lane ได้เฉพาะวันที่ 19 ธันวาคม เท่านั้น และบัตรวันที่ 20 ธันวาคม จะสามารถเข้าซื้อสินค้าในแถว Special Lane ได้เฉพาะวันที่ 20 ธันวาคม เท่านั้น )\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e- ในการเข้าซื้อสินค้า แสดงบัตรเข้างานตัวจริงเท่านั้น\u0026nbsp; (บัตรแข็งเท่านั้น ไม่รับภาพถ่าย Screenshot อีเมล หรือใบยืนยันคำสั่งซื้อในทุกกรณี)\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u0026nbsp;\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e- กรณีท่านต้องการซื้อสินค้าในวันอื่น ๆ ที่ไม่ตรงกับวันที่ท่านได้รับสิทธิ์ สามารถลงทะเบียนล่วงหน้า หรือรับบัตรคิวเข้าซื้อสินค้าสำหรับผู้ถือบัตรเข้างานทั่วไปได้ตามปกติ\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u0026nbsp;\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eผลการตัดสินของบริษัทฯ ถือเป็นที่สิ้นสุด ทางบริษัทฯ ขอสงวนสิทธิ์ในการเปลี่ยนแปลงเงื่อนไข โดยไม่จำเป็นต้องแจ้งให้ทราบล่วงหน้า และหากตรวจพบการกระทำ\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eที่ขัดต่อเงื่อนไขหรือกฎระเบียบของบริษัทฯ คำตัดสินของบริษัทฯ ถือเป็นที่สิ้นสุด\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u0026nbsp;\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eบริษัทฯ ไม่รับรองการจองพื้นที่ การจัดลำดับคิว หรือการแจกบัตรคิวในรูปแบบใด ๆ ที่ไม่ได้ดำเนินการโดยบริษัทฯ อย่างเป็นทางการ และขอความร่วมมือทุกท่าน\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eงดการจองพื้นที่ล่วงหน้า การฝากคิว หรือการกระทำใด ๆ ที่อาจก่อให้เกิดความไม่เป็นระเบียบภายในพื้นที่งาน เพื่อให้การเข้าซื้อสินค้าเป็นไปอย่างเรียบร้อยและเป็นธรรม\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eกับผู้เข้าร่วมงานทุกท่าน\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eขอขอบคุณสำหรับความร่วมมือด้วยดีจากทุกท่าน\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cbr\u003e",
        "event_condition_en": "\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eTo ensure orderly access to GMMTV OFFICIAL MERCHANDISE at \u003c/span\u003e\u003cspan\u003e\u0026nbsp;JASP.ER TEMPTATION CONCERT\u003c/span\u003e\u003cspan\u003e on December\u0026nbsp; 18 - 20, 2026\u003cbr\u003eFor Event Ticket Holders\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eThe Company will open registration for the first 300 merchandise purchase queue slots for \u003c/span\u003e\u003cspan\u003eJASP.ER TEMPTATION CONCERT ticket holders \u003c/span\u003e\u003cspan\u003eon \u003c/span\u003e\u003cspan\u003eDecember 14, 2026, at 12:00 PM via the website:\u003c/span\u003e\u003ca href=\"http://register.gmm-tv.com\"\u003e\u003cspan\u003e \u003c/span\u003e\u003c/a\u003e\u003ca href=\"http://register.gmm-tv.com\"\u003e\u003cspan\u003eregister.gmm-tv.com\u003c/span\u003e\u003c/a\u003e\u003cbr\u003e\u003cspan\u003eTicket holders for any concert day may register to purchase merchandise without restrictions on which day or how many days they purchase. (For example, a ticket holder for December 18 may register to purchase merchandise on December 18, December 19 and December 20 as well.)\u0026nbsp;\u003cbr\u003eRegistration requires the reference number (REF NO.) on the event ticket only. Slots will be allocated on a first-come, first-served basis according to the order of registration. If any of the first 300 registrants provide incomplete information, fail to meet the registration requirements, or are found to have submitted duplicate registrations, they will be disqualified, and their slots will be allocated to the next eligible registrants in order.\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eThe Company will announce the names of those allocated the first 300 queue slots on \u003c/span\u003e\u003cspan\u003eDecember 15, 2026, at 1:00 PM via the website:\u003c/span\u003e\u003ca href=\"http://register.gmm-tv.com\"\u003e\u003cspan\u003e \u003c/span\u003e\u003c/a\u003e\u003ca href=\"http://register.gmm-tv.com\"\u003e\u003cspan\u003eregister.gmm-tv.com\u003c/span\u003e\u003c/a\u003e\u003cbr\u003e\u003cspan\u003eQueue positions will follow the order in the results announcement. The Company’s decision is final. The Company reserves the right to change the terms and conditions without prior notice.\u003cbr\u003eVerification for the First 300 Eligible Registrants : Eligible registrants must check in to verify their eligibility for their registered purchase day at the front entrance, \u003c/span\u003e\u003cspan\u003eIMPACT Arena, Muang Thong Thani\u003c/span\u003e\u003cspan\u003e, between 7:00 – 7:45 AM.\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eThe following must be presented:\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e-Original event ticket only (physical ticket card only; photographs, screenshots, emails, or order confirmations will not be accepted under any circumstances). Physical event tickets may be collected until \u003c/span\u003e\u003cspan\u003eDecember 11\u003c/span\u003e\u003cspan\u003e, 2026, at ThaiTicketMajor outlets (11 main branches; check locations at \u003c/span\u003e\u003cspan\u003ehttps://corporate.thaiticketmajor.com/outlet-location.php\u003c/span\u003e\u003cspan\u003e). If you are unable to collect your ticket by this date, you may collect it at the ThaiTicketMajor booth at the venue. On-site ticket collection is available only for that day’s event, from 8:00 AM – 7:30 PM.\u003cbr\u003e- Original ID card or passport matching the registered name (Photos, screenshots, or emails will not be accepted under any circumstances).\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eThe company reserves the right to eligible registrants only. This registration is non-transferable and the registered name cannot be changed.\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003ePlease note that if an eligible registrant arrives after the merchandise booth has opened, the company reserves the right to have them join the current queue and their original queue position will be cancelled.\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eFor General Ticket Holders :\u003c/span\u003e\u003cspan\u003e Ticket holders who are not among the first 300 eligible registrants may collect a walk-in queue number for merchandise purchases from 9:00 AM – 12:00 PM. The queue starts from 301 onwards.\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eFor General Customers (with or without a concert ticket) : \u003c/span\u003e\u003cspan\u003eGeneral customers may queue for merchandise purchases as normal from 12:00 PM onwards.\u003cbr\u003eFor ticket holders with 6,900 / 5,900 and 5,500 THB tickets who are eligible for the Special Lane\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e- Tickets priced at \u003c/span\u003e\u003cspan\u003e6,900 / 5,900 and 5,500 \u003c/span\u003e\u003cspan\u003eTHB are valid for merchandise purchases on their respective show day only. (December 18 tickets are eligible for the Special Lane on December 18\u0026nbsp; only; December 19\u0026nbsp; tickets are eligible for the Special Lane on December 19 and December 20\u0026nbsp; tickets are eligible for the Special Lane on December 20 only)\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e- To enter the Special Lane, a physical concert ticket must be presented (Hard plastic card only — photos, screenshots, emails, or purchase\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003econfirmations will not be accepted under any circumstances).\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e- If you wish to purchase merchandise on a day other than your eligible day, you may register in advance or collect a walk-in queue number\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eas a general ticket holder.\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eThe company's decision is final. The company reserves the right to change the terms and conditions without prior notice. In the event that any violation of the company's terms or regulations are found, the company's decision shall be final.\u0026nbsp;\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\t\u003c/span\u003e\u003c/span\u003e\u003cspan\u003ePlease be informed that the company does not recognize any form of spot reservations, self-queue organizing, or queue number distribution that is not officially conducted by the company. We kindly ask for everyone's cooperation to refrain from reserving spots in advance, holding queue positions on behalf of others, or any actions that may cause disorder within the event area, in order to ensure a smooth and fair purchasing\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003eexperience for everyone.\u0026nbsp;\u003cbr\u003e\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003e\u003cspan\u003e\u003c/span\u003e\u003c/span\u003e\u003cspan\u003eWe appreciate everyone's kind cooperation.\u003c/span\u003e\u003c/p\u003e\u003cp\u003e\u003c/p\u003e\u003cbr\u003e\u003cbr\u003e\u003cbr\u003e",
        "quota_per_email": 1,
        "screen_rounds": [
            {
                "screen_round_id": 9,
                "label": "18 DEC 26 08:00",
                "is_open": false,
                "is_full": false,
                "label_artist_th": "",
                "label_artist_en": ""
            },
            {
                "screen_round_id": 10,
                "label": "19 DEC 26 08:00",
                "is_open": false,
                "is_full": false,
                "label_artist_th": "",
                "label_artist_en": ""
            },
            {
                "screen_round_id": 11,
                "label": "20 DEC 26 08:00",
                "is_open": false,
                "is_full": false,
                "label_artist_th": "",
                "label_artist_en": ""
            }
        ]
    },
    "errors": null,
    "message": "Event retrieved",
    "meta": {
        "elapsed_ms": 4,
        "request_id": "0028jvwfeeW7N-00000UAYgw0o-000000000022718",
        "timestamp": "2026-12-10T17:46:33Z"
    },
    "status": "success"
}
```

- 提交表单返回值

规则如下：
1. HTTP 2xx，且 is_waiting_request=true
等待 retry_after_ms，获取新 captcha 后重试。
2. HTTP 2xx，且没有 is_waiting_request
前端直接按提交成功处理。即使响应缺少 id，也会得到空字符串 id=""，随后跳转历史页。
3. HTTP 非 2xx
请求封装抛出 ApiError。调用方特殊处理：
```
identity_value_already_used → 证件已使用
round_full                  → 场次已满
其他 message/error           → 普通接口错误
```

## CF盾
Sitekey怎么找？
1. source搜搜sitekey
2. 定位变量
3. 根据变量名，找v =

## cf_clearance
这一步比较麻烦，首先要get请求 https://register.gmm-tv.com/event
如果此前没有令牌，必定会403，此时会下发一段cf验证的html
```html
<!DOCTYPE html>
<html lang="en-US">
    <head>
        <title>Just a moment...</title>
        <meta http-equiv="Content-Type" content="text/html; charset=UTF-8">
        <meta http-equiv="X-UA-Compatible" content="IE=Edge">
        <meta name="robots" content="noindex,nofollow">
        <meta name="viewport" content="width=device-width,initial-scale=1">
        <meta http-equiv="content-security-policy" content="default-src &#39;none&#39;; script-src &#39;nonce-DtfiufQCeINI2WjA2HScgs&#39; &#39;unsafe-eval&#39; https://challenges.cloudflare.com; script-src-attr &#39;none&#39;; style-src &#39;unsafe-inline&#39;; img-src &#39;self&#39; https://challenges.cloudflare.com; connect-src &#39;self&#39; https://challenges.cloudflare.com; frame-src &#39;self&#39; https://challenges.cloudflare.com blob:; child-src &#39;self&#39; https://challenges.cloudflare.com blob:; worker-src blob:; form-action http: https:; base-uri &#39;self&#39;">
        <style>
            * {
                box-sizing: border-box;
                margin: 0;
                padding: 0
            }

            html {
                line-height: 1.15;
                -webkit-text-size-adjust: 100%;
                color: #313131;
                font-family: system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"Helvetica Neue",Arial,"Noto Sans",sans-serif,"Apple Color Emoji","Segoe UI Emoji","Segoe UI Symbol","Noto Color Emoji"
            }

            body {
                display: flex;
                flex-direction: column;
                height: 100vh;
                min-height: 100vh
            }

            .main-content {
                margin: 8rem auto;
                padding-left: 1.5rem;
                max-width: 60rem
            }

            @media (width <= 720px) {
                .main-content {
                    margin-top: 4rem
                }
            }

            #challenge-error-text {
                background-image: url("data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIzMiIgaGVpZ2h0PSIzMiIgZmlsbD0ibm9uZSI+PHBhdGggZmlsbD0iI0IyMEYwMyIgZD0iTTE2IDNhMTMgMTMgMCAxIDAgMTMgMTNBMTMuMDE1IDEzLjAxNSAwIDAgMCAxNiAzbTAgMjRhMTEgMTEgMCAxIDEgMTEtMTEgMTEuMDEgMTEuMDEgMCAwIDEtMTEgMTEiLz48cGF0aCBmaWxsPSIjQjIwRjAzIiBkPSJNMTcuMDM4IDE4LjYxNUgxNC44N0wxNC41NjMgOS41aDIuNzgzem0tMS4wODQgMS40MjdxLjY2IDAgMS4wNTcuMzg4LjQwNy4zODkuNDA3Ljk5NCAwIC41OTYtLjQwNy45ODQtLjM5Ny4zOS0xLjA1Ny4zODktLjY1IDAtMS4wNTYtLjM4OS0uMzk4LS4zODktLjM5OC0uOTg0IDAtLjU5Ny4zOTgtLjk4NS40MDYtLjM5NyAxLjA1Ni0uMzk3Ii8+PC9zdmc+");
                background-repeat: no-repeat;
                background-size: contain;
                padding-left: 34px
            }
        </style>
        <meta http-equiv="refresh" content="360">
    </head>
    <body>
        <div class="main-wrapper" role="main">
            <div class="main-content">
                <noscript>
                    <div class="h2">
                        <span id="challenge-error-text">Enable JavaScript and cookies to continue</span>
                    </div>
                </noscript>
            </div>
        </div>
        <script nonce="DtfiufQCeINI2WjA2HScgs">
            (function() {
                window._cf_chl_opt = {
                    cFPWv: 'b',
                    cH: 'CujppjAbTdqKB4uMMbqJXJHzte6xxUNR0Vroqhu9Wvs7NIaMeA0U9TK2FkIszSosuxw9S5zL44Ny6Ko_TzKsp_akyCbLcj77H7ou2LQ6Ir_2bLyDb2sPTjqcelogvO59GQ',
                    cITimeS: '1797084175',
                    cN: 'DtfiufQCeINI2WjA2HScgs',
                    cRay: 'a68d44fe7e269992',
                    cTplC: 0,
                    cTplO: 0,
                    cTplV: 5,
                    cType: 'managed',
                    cUPMDTk: "/event?__cf_chl_tk=ClLLxcfJKhs7gs7Q-9V6SZ-6xEYPpQqHj869VS9-mJRoNnklmTz0LuQZVyWpXaEq4WfRF7ENKdjHpEYi2lxLeuJK0LdE0shPfJRvRVzdZB0Jmm30kkn4z5Xk0eLzcMUncH8SubwODtu5q7pRFR4tjrzT0R2iFU-B1ZXzhw",
                    cvId: '3',
                    cZone: 'register.gmm-tv.com',
                    fa: "/event?__cf_chl_f_tk=ClLLxcfJKhs7gs7Q-9V6SZ-6xEYPpQqHj869VS9-mJRoNnklmTz0LuQZVyWpXaEq4WfRF7ENKdjHpEYi2lxLeuJK0LdE0shPfJRvRVzdZB0Jmm30kkn4z5Xk0eLzcMUncH8SubwODtu5q7pRFR4tjrzT0R2iFU-B1ZXzhw",
                    md: 'CixgpOBGr-5uOgta7KxKRix1nNOzH-uFSGvpbo0snuk17NSZAaeZT_trg4mBarZWxhmzqovmlSiI3tyXMRzDDNnMGLpVzM2OXFgH0cpxlo7P7UIFMIOBj5DQjDoHGzSYKc34kcnpeIEpBxoYXr3tL_DgcGQn-SQwWIH3TasbV5pvm_78d8ZmYrvn9-D5ND48ckDXkUSg5HHs1CVH4jUq9SQGQinYh9GDGkgH-z3iUCguJow0-a5QxM_ub59el9IcU0tfXGq9XPKu-VzS-nNpfwO-wI2O8vtes9uVBFeDz72YRfZH8Y4xcbcRjSIDaEW8h1agasRGybLROgen6PNLBQtqBcsiMaHH3H9GVRp7thyWRIVJmi0e41-YcaPN_Od9VXCyrf9X5SWEw8cUCijLKDS5u1UCVTuzLxBJTmUaJjsyRfIBLjMsnmpP7DhvmvskZ47LXQuJK_kAqXH-WUH3DX6w5kvBySZeBM__U0PM4ZYVRfFQffUQPppku7RV2hPXFr3_t4U3lu1KEukYo8-23O8g1fygp02h1OdikRgeXT3eLwvPLeOYPj8zV3xgH7BBhFeMoRI',
                    mdrd: '',
                };
                var a = document.createElement('script');
                a.nonce = 'DtfiufQCeINI2WjA2HScgs';
                a.src = '/cdn-cgi/challenge-platform/h/b/orchestrate/chl_page/v1?ray=a68d44fe7e269992';
                window._cf_chl_opt.cOgUHash = location.hash === '' && location.href.indexOf('#') !== -1 ? '#' : location.hash;
                window._cf_chl_opt.cOgUQuery = location.search === '' && location.href.slice(0, location.href.length - window._cf_chl_opt.cOgUHash.length).indexOf('?') !== -1 ? '?' : location.search;
                if (window.history && window.history.replaceState) {
                    var ogU = location.pathname + window._cf_chl_opt.cOgUQuery + window._cf_chl_opt.cOgUHash;
                    history.replaceState(null, null, "/event?__cf_chl_rt_tk=ClLLxcfJKhs7gs7Q-9V6SZ-6xEYPpQqHj869VS9-mJRoNnklmTz0LuQZVyWpXaEq4WfRF7ENKdjHpEYi2lxLeuJK0LdE0shPfJRvRVzdZB0Jmm30kkn4z5Xk0eLzcMUncH8SubwODtu5q7pRFR4tjrzT0R2iFU-B1ZXzhw" + window._cf_chl_opt.cOgUHash);
                    a.onload = function() {
                        history.replaceState(null, null, ogU);
                    }
                }
                document.getElementsByTagName('head')[0].appendChild(a);
            }());
        </script>
    </body>
</html>
```
在经过一些列cf盾的验证后，会向 https://register.gmm-tv.com/event 发送一段post请求，请求体如下：
```
c4393b762f8aff4005be857a0a72cd8e7f9f527a851e53baa73d697af6f89364: CixgpOBGr-5uOgta7KxKRix1nNOzH-uFSGvpbo0snuk17NSZAaeZT_trg4mBarZWxhmzqovmlSiI3tyXMRzDDNnMGLpVzM2OXFgH0cpxlo7P7UIFMIOBj5DQjDoHGzSYKc34kcnpeIEpBxoYXr3tL_DgcGQn-SQwWIH3TasbV5pvm_78d8ZmYrvn9-D5ND48ckDXkUSg5HHs1CVH4jUq9SQGQinYh9GDGkgH-z3iUCguJow0-a5QxM_ub59el9IcU0tfXGq9XPKu-VzS-nNpfwO-wI2O8vtes9uVBFeDz72YRfZH8Y4xcbcRjSIDaEW8h1agasRGybLROgen6PNLBQtqBcsiMaHH3H9GVRp7thyWRIVJmi0e41-YcaPN_Od9VXCyrf9X5SWEw8cUCijLKDS5u1UCVTuzLxBJTmUaJjsyRfIBLjMsnmpP7DhvmvskZ47LXQuJK_kAqXH-WUH3DX6w5kvBySZeBM__U0PM4ZYVRfFQffUQPppku7RV2hPXFr3_t4U3lu1KEukYo8-23O8g1fygp02h1OdikRgeXT3eLwvPLeOYPj8zV3xgH7BBhFeMoRI
e8293319eaecfdfa888d2ebe173cf3e2b877a1d6db00005b9850edb1dd8e7725: CuFL0Teq_JXMvOSEQVN6rOOEv8pJsj09aUHXFewN-kCmNGXAl05rqaHVK1ZpxN-l_SPODMeqsF4QTRYJakx1zzS38irwpXBDdbsMXPfXpQ4BK9AlGitB8S2QDNYZD_4nQzwzXvGoWojl0jJ0QLZi-9sIWXEkmgrLVWE6mxPQkDUcWl890qqnsmCMvlO4cFq5rq-GRs2wBdjBCrFnB5wsy-KOS2YTrhK4mPScaujQSX5jO8GVQbrbDr3kbf5MC0j5dToWJA4
```
其中，key：c4393b762f8aff4005be857a0a72cd8e7f9f527a851e53baa73d697af6f89364 由下列规则计算而来：
SHA256("md/" + token)，token就是cUPMDTk 中 __cf_chl_tk 的值
也就是说，本次请求的c4393b762f8aff4005be857a0a72cd8e7f9f527a851e53baa73d697af6f89364，等于SHA256(md/ClLLxcfJKhs7gs7Q-9V6SZ-6xEYPpQqHj869VS9-mJRoNnklmTz0LuQZVyWpXaEq4WfRF7ENKdjHpEYi2lxLeuJK0LdE0shPfJRvRVzdZB0Jmm30kkn4z5Xk0eLzcMUncH8SubwODtu5q7pRFR4tjrzT0R2iFU-B1ZXzhw)
他的value为_cf_chl_opt.md，就在cf验证的html里面

key：e8293319eaecfdfa888d2ebe173cf3e2b877a1d6db00005b9850edb1dd8e7725的计算方式是 SHA256("mdrd/" + token)，value是_cf_chl_opt.mdrd



## 提交表单结果
```json
{
  "data": null,
  "errors": "register_not_open",
  "message": "register_not_open",
  "meta": {
    "elapsed_ms": 297,
    "request_id": "0028l9NMjwrt9-00000UAppt7P-000000000026588",
    "timestamp": "2026-12-13T19:33:50Z"
  },
  "status": "error"
}
```

## TODO



- https://register.gmm-tv.com/event/jasper-temptation-concert 页面有哪些东西需要关注
- https://register.gmm-tv.com/event/jasper-temptation-concert/terms?round=9 页面携带的cf_clearance是怎么计算出来
- 后续流程