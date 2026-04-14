"# Go-Backend-API-CRUD-And-Authentication" 
🚀 Go Backend API (Todo System)

สรุปการทำงานของระบบ Backend ที่พัฒนาด้วยภาษา Go โดยเน้นความเรียบง่ายและปลอดภัยค่ะ เหมียว~

🛠 เทคโนโลยีที่ใช้ (Tech Stack)

Framework: Gin Gonic (จัดการ HTTP Request)

Database: MySQL ผ่าน GORM (จัดการข้อมูลได้ง่ายไม่ต้องเขียน SQL เอง)

Security: JWT (ยืนยันตัวตน) & Bcrypt (เข้ารหัสรหัสผ่าน)

Configuration: Godotenv (โหลดค่าความลับจาก .env)

🏗 โครงสร้างระบบ (System Logic)

1. การจัดการความลับ (Security First)

ใช้ฟังก์ชัน goDotEnvVariable เพื่อดึงค่า SECRET_DATABASE_KEY และ SECRET_PUBLIC_KEY จากไฟล์ .env เพื่อความปลอดภัย ไม่ให้ความลับหลุดไปใน Repo เหมียว

2. ระบบสมาชิก (User & Auth)

Register: รับ Username/Password แล้วนำรหัสไป Hash ก่อนเก็บลงฐานข้อมูล

Login: ตรวจสอบรหัสผ่าน ถ้าถูกต้องจะออก JWT Token ที่มีอายุ 24 ชั่วโมงให้ใช้งาน

AuthMiddleware: เป็นด่านตรวจว่า Request ที่ส่งมามี Token ที่ถูกต้องไหม ถ้าไม่มีจะถูกปัดตกทันทีค่ะ เหมียว

3. ระบบจัดการงาน (Todo CRUD)

Create: เพิ่มงานใหม่ลงในฐานข้อมูล

Read: ดูงานทั้งหมด (แบบสาธารณะ) หรือดูเฉพาะ ID (ต้องมี Token)

Update: แก้ไขสถานะหรือชื่อของงาน

Delete: ลบงานทิ้งออกจากระบบ

🛣 รายการ Endpoint (Routes)

Method

Path

Description

การเข้าถึง

POST

/register

สมัครสมาชิกใหม่

สาธารณะ

POST

/login

เข้าสู่ระบบเพื่อรับ Token

สาธารณะ

GET

/todos

ดูรายการงานทั้งหมด

สาธารณะ

GET

/todos/edit/:id

ดึงข้อมูลงานตาม ID

🔐 ต้องมี Token

POST

/todos

เพิ่มงานใหม่

🔐 ต้องมี Token

PUT

/todos/:id

แก้ไขข้อมูลงาน

🔐 ต้องมี Token

DELETE

/todos/:id

ลบงาน

🔐 ต้องมี Token

💡 จุดเด่นของโค้ดนี้

CORS Enabled: อนุญาตให้ Frontend เรียกใช้ได้เลยไม่ติด Block

Clean JSON: ใน Struct User มีการใส่ json:"-" ที่ Password เพื่อไม่ให้ส่งรหัสผ่านหลุดออกไปทาง API ค่ะ เอเธนส์~ เหมียว!