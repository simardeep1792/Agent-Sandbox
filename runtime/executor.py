import subprocess
import time
import os
import tempfile
import resource


def execute_code(code: str, timeout_seconds: int) -> dict:
    start_time = time.time()
    
    # Write code to temporary file
    with tempfile.NamedTemporaryFile(mode='w', suffix='.py', delete=False) as f:
        f.write(code)
        temp_file = f.name
    
    try:
        # Set resource limits for child process
        def set_limits():
            resource.setrlimit(resource.RLIMIT_CPU, (timeout_seconds, timeout_seconds))
            resource.setrlimit(resource.RLIMIT_AS, (512 * 1024 * 1024, 512 * 1024 * 1024))  # 512MB
            resource.setrlimit(resource.RLIMIT_NPROC, (10, 10))  # Max 10 processes
            resource.setrlimit(resource.RLIMIT_NOFILE, (50, 50))  # Max 50 file descriptors
        
        # Execute code with restricted environment
        env = {
            'PATH': '/usr/local/bin:/usr/bin:/bin',
            'HOME': '/home/sandbox',
            'USER': 'sandbox',
            'PYTHONPATH': '',
            'PYTHONDONTWRITEBYTECODE': '1',
            'PYTHONUNBUFFERED': '1'
        }
        
        process = subprocess.Popen(
            ['python3', '-u', temp_file],
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
            env=env,
            preexec_fn=set_limits,
            cwd='/tmp'
        )
        
        try:
            stdout, stderr = process.communicate(timeout=timeout_seconds)
            exit_code = process.returncode
        except subprocess.TimeoutExpired:
            process.kill()
            stdout, stderr = process.communicate()
            exit_code = -1
            stderr = f"Execution timed out after {timeout_seconds} seconds\n" + stderr
        
        execution_time_ms = int((time.time() - start_time) * 1000)
        
        return {
            'stdout': stdout[:10000],  # Limit output size
            'stderr': stderr[:10000],
            'exit_code': exit_code,
            'execution_time_ms': execution_time_ms
        }
        
    finally:
        # Clean up temporary file
        try:
            os.unlink(temp_file)
        except:
            pass