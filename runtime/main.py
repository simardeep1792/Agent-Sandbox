import os
import signal
import logging
from contextlib import asynccontextmanager
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field
import uvicorn

from executor import execute_code

logging.basicConfig(
    level=logging.INFO,
    format='{"time":"%(asctime)s","level":"%(levelname)s","message":"%(message)s"}'
)
logger = logging.getLogger(__name__)


class ExecuteRequest(BaseModel):
    code: str = Field(..., max_length=100000)
    timeout_seconds: int = Field(default=30, ge=1, le=60)


class ExecuteResponse(BaseModel):
    stdout: str
    stderr: str
    exit_code: int
    execution_time_ms: int


class HealthResponse(BaseModel):
    status: str
    version: str


@asynccontextmanager
async def lifespan(app: FastAPI):
    logger.info("Sandbox runtime starting")
    yield
    logger.info("Sandbox runtime shutting down")


app = FastAPI(lifespan=lifespan)


@app.get("/health", response_model=HealthResponse)
async def health():
    return HealthResponse(status="healthy", version="1.0.0")


@app.post("/execute", response_model=ExecuteResponse)
async def execute(request: ExecuteRequest):
    logger.info(f"Executing code with timeout {request.timeout_seconds}s")
    
    try:
        result = execute_code(request.code, request.timeout_seconds)
        logger.info(f"Execution completed with exit code {result['exit_code']}")
        return ExecuteResponse(**result)
    except Exception as e:
        logger.error(f"Execution failed: {str(e)}")
        raise HTTPException(status_code=500, detail="Execution failed")


def handle_shutdown(signum, frame):
    logger.info(f"Received signal {signum}, shutting down")
    raise SystemExit(0)


if __name__ == "__main__":
    signal.signal(signal.SIGTERM, handle_shutdown)
    signal.signal(signal.SIGINT, handle_shutdown)
    
    port = int(os.getenv("PORT", "8000"))
    uvicorn.run(app, host="0.0.0.0", port=port, log_level="info")