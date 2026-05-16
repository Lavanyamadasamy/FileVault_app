# FileVault

FileVault is a secure file management system built with React (frontend) and Go (backend). It supports user authentication, file uploads, and real-time progress tracking.

---

## Tech Stack

- **Frontend**: React + TypeScript + Sass  
- **Backend**: Go  + PostgreSQL  
- **Auth**: JWT-based authentication  
- **Storage**:  MinIO (S3-compatible object storage)  
- **Deployment**: Docker + Docker Compose  

---

## Folder Structure

```
filevault-app/
├── backend/
│   ├── cmd/
│   └── internal/
├── frontend/
│   ├── src/
│   └── public/
├── docker-compose.yml
├── README.md
```

---

##  Getting Started

###  Backend Setup (Run Locally For Development & Debugging)

```bash
cd backend
go mod tidy
go run cmd/main.go
```

###  Frontend Setup (Run Locally For Development & Debugging)

```bash
cd frontend
npm install
npm run dev
```

---

##  Environment Variables

### Backend `.env`

```env
PORT=8080
DB_URL=postgres://your_user:your_password@localhost:5432/filevault
JWT_SECRET=your_jwt_secret_key

# MinIO Configuration
MINIO_ENDPOINT=filevault-minio:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_BUCKET=filevault
```

### Frontend `.env`

```env
VITE_API_URL=http://localhost:8080
```

---

## Features

- **User Authentication**  
  Secure JWT-based login and registration with protected API access

- **Multiple File Upload**  
  Drag & drop interface supporting PDF, CSV, and TXT files

- **Real-Time Upload Progress**  
  Visual progress bars powered by chunked upload tracking and buffered UI updates. Each file is uploaded in 5MB chunks with immediate progress feedback and consistent status flushing every 500ms.

- **Background File Processing**  
- Worker pool (Goroutines) picks up uploaded files for extraction
- Uses `pdftotext`
- Emits real-time Server-Sent Events (SSE) for each milestone:
- UploadStarted, StoredInMinIO, TextExtracted, Completed

- **Dashboard View**  
  Displays uploaded files with status indicators: Uploaded, Processing, Completed

- **Search Functionality**  
- Extracted text is normalized, compressed, and truncated
- Stored in PostgreSQL and indexed using `tsvector`
- Supports full-text search and partial match fallback (`ILIKE`)

- **File Preview**  
  Inline rendering of PDF, CSV, and TXT files.

- **Secure File Download**  
  Authenticated endpoint with proper headers for safe file retrieval

- **MinIO-Based File Storage**  
  All uploaded files are securely stored in MinIO, enabling scalable object storage and seamless preview/download functionality
  ## MinIO Console Access
  Once the stack is running, you can access the MinIO web console at:

**URL**: [http://localhost:9001] 
**Username**: `minioadmin`  
**Password**: `minioadmin`
  Use this console to inspect uploaded files, manage buckets, and monitor storage.

- **Chunked Upload with Retry/Cancel Support**  
  Files are uploaded in 5MB chunks with real-time progress tracking. Supports automatic retry on network failure and user-triggered cancellation. Offline detection via navigator.onLine and timeout logic via fetchWithTimeout.

- **Modular Backend Architecture**  
  Clean separation of concerns with RESTful routing and middleware

- **CORS-Enabled Communication**  
  Seamless frontend-backend integration across environments


---

##  Development Notes

- Backend runs on `http://localhost:8080`  
- Frontend runs on `http://localhost:3000`  
- Use Postman to test API endpoints  

---

##  Docker Setup (Run with Docker)

```bash
docker-compose up --build
```

---


