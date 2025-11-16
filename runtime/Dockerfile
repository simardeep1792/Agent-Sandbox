FROM python:3.11-slim

RUN useradd -m -u 1000 -s /bin/bash sandbox && \
    mkdir -p /home/sandbox /tmp /var/tmp && \
    chown -R sandbox:sandbox /home/sandbox /tmp /var/tmp

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY main.py executor.py ./

USER sandbox

EXPOSE 8000

CMD ["python", "-u", "main.py"]