# k8smanager 参照实例（对比测试用，非生产）
# 单容器：Django + Daphne(ASGI) + 前端 dist（Django 直接托管 SPA，DEBUG 必开）
FROM python:3.12-slim

ENV TZ=Asia/Shanghai \
    PYTHONUNBUFFERED=1 \
    PIP_DISABLE_PIP_VERSION_CHECK=1 \
    DJANGO_DEBUG=true \
    DJANGO_ALLOWED_HOSTS='*' \
    TRUSTED_PROXY_IPS='172.16.0.0/12,127.0.0.1/32'

WORKDIR /app
COPY backend/requirements.txt /tmp/requirements.txt
RUN pip install --no-cache-dir -i https://mirrors.aliyun.com/pypi/simple/ -r /tmp/requirements.txt \
 || pip install --no-cache-dir -r /tmp/requirements.txt

COPY backend/ /app/backend/
COPY front-dist /app/front/dist
COPY front-public /app/front/public
COPY db-seed.sqlite3 /app/seed/db.sqlite3
COPY entrypoint.sh /app/entrypoint.sh

RUN chmod +x /app/entrypoint.sh \
 && useradd -m -u 10001 appuser \
 && mkdir -p /app/data /app/front/public/uploads \
 && chown -R appuser:appuser /app

USER appuser
WORKDIR /app/backend
EXPOSE 8000
ENTRYPOINT ["/app/entrypoint.sh"]
CMD ["daphne", "-b", "0.0.0.0", "-p", "8000", "backend.asgi:application"]
