# 🚀 Go Backend API (Todo System)

สรุปการทำงานของระบบ Backend ที่พัฒนาด้วยภาษา Go โดยเน้นความเรียบง่ายและปลอดภัย

---

## 🛠 เทคโนโลยีที่ใช้ (Tech Stack)

* **Framework:** Gin Gonic (จัดการ HTTP Request)
* **Database:** MySQL ผ่าน GORM (จัดการข้อมูลได้ง่าย ไม่ต้องเขียน SQL เอง)
* **Security:** JWT (ยืนยันตัวตน) & Bcrypt (เข้ารหัสรหัสผ่าน)
* **Configuration:** Godotenv (โหลดค่าความลับจากไฟล์ `.env`)

---

## 🏗 โครงสร้างระบบ (System Logic)

### 1. การจัดการความลับ (Security First)
ใช้ฟังก์ชัน `goDotEnvVariable` เพื่อดึงค่า `SECRET_DATABASE_KEY` และ `SECRET_PUBLIC_KEY` จากไฟล์ `.env` เพื่อความปลอดภัย และป้องกันไม่ให้ความลับหลุดไปใน Repository

### 2. ระบบสมาชิก (User & Auth)
* **Register:** รับ Username/Password แล้วนำรหัสผ่านไป Hash ก่อนจัดเก็บลงฐานข้อมูล
* **Login:** ตรวจสอบรหัสผ่าน หากถูกต้องระบบจะออก JWT Token ที่มีอายุการใช้งาน 24 ชั่วโมง
* **AuthMiddleware:** ทำหน้าที่เป็นด่านตรวจจับ Request ที่ส่งมา หากไม่มี Token ที่ถูกต้องจะถูกปฏิเสธทันที

### 3. ระบบจัดการงาน (Todo CRUD)
* **Create:** เพิ่มรายการงานใหม่ลงในฐานข้อมูล
* **Read:** ดูรายการงานทั้งหมด (สาธารณะ) หรือดึงข้อมูลเฉพาะ ID (ต้องใช้ Token)
* **Update:** แก้ไขข้อมูลหรือสถานะของงาน
* **Delete:** ลบรายการงานออกจากระบบ

---

## 🛣 รายการ Endpoint (Routes)

| Method | Path | Description | การเข้าถึง |
| :--- | :--- | :--- | :--- |
| `POST` | `/register` | สมัครสมาชิกใหม่ | 🌐 สาธารณะ |
| `POST` | `/login` | เข้าสู่ระบบเพื่อรับ Token | 🌐 สาธารณะ |
| `GET` | `/todos` | ดูรายการงานทั้งหมด | 🌐 สาธารณะ |
| `GET` | `/todos/edit/:id` | ดึงข้อมูลงานตาม ID | 🔐 ต้องมี Token |
| `POST` | `/todos` | เพิ่มงานใหม่ | 🔐 ต้องมี Token |
| `PUT` | `/todos/:id` | แก้ไขข้อมูลงาน | 🔐 ต้องมี Token |
| `DELETE` | `/todos/:id` | ลบงาน | 🔐 ต้องมี Token |

---

## 💡 จุดเด่นของระบบ

* **CORS Enabled:** เปิดสิทธิ์ให้ Frontend สามารถเรียกใช้งาน API ได้ทันทีโดยไม่ติด Block
* **Clean JSON:** ภายใน Struct ของ User มีการกำหนด `json:"-"` ที่ฟิลด์ Password เพื่อป้องกันไม่ให้รหัสผ่านหลุดออกไปพร้อมกับการตอบกลับของ API