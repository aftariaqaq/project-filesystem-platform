# FS Console Web

Independent frontend project for the Project Filesystem Platform.

## Stack

- React 18
- Vite
- TypeScript
- React Router
- TanStack Query
- Zustand
- Ant Design
- Lucide React

## Local Development

```bash
cd fs-console-web
npm install
npm run dev
```

The Vite dev server runs on `http://127.0.0.1:3000` and proxies `/api/*` to `http://127.0.0.1:9424/*`.

## Default Connection Settings

- API Base URL: `/api`
- Control Token: empty by default
- Data Token: empty by default
- Collection Token: empty by default
- Admin Token: empty by default

## Production Proxy Example

```nginx
server {
    listen 80;
    server_name your-domain.example;

    location / {
        root /srv/fs-console-web/dist;
        index index.html;
        try_files $uri $uri/ /index.html;
    }

    location /api/ {
        rewrite ^/api/(.*)$ /$1 break;
        proxy_pass http://127.0.0.1:9424;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```