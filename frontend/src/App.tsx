import React, { useState, useRef } from 'react'
import { Editor } from '@monaco-editor/react'
import { Play, Clock, CheckCircle, XCircle, Shield, Cpu, HardDrive, Zap } from 'lucide-react'

interface ExecutionResult {
  id: string
  status: 'pending' | 'running' | 'completed' | 'failed' | 'timeout'
  stdout?: string
  stderr?: string
  exit_code?: number
  execution_time_ms?: number
  created_at: string
  completed_at?: string
}

function App() {
  const [code, setCode] = useState(`# Welcome to Agent Sandbox!
# Write Python code here and execute it securely in an isolated container

import sys
import time

print("🚀 Hello from Agent Sandbox!")
print(f"Python version: {sys.version}")

# Demonstrate some computation
numbers = list(range(1, 101))
total = sum(numbers)
print(f"Sum of 1-100: {total}")

# Show execution environment
import os
print(f"Current user: {os.getenv('USER', 'unknown')}")
print(f"Working directory: {os.getcwd()}")

print("✅ Execution completed successfully!")`)

  const [result, setResult] = useState<ExecutionResult | null>(null)
  const [isExecuting, setIsExecuting] = useState(false)
  const editorRef = useRef(null)

  const API_BASE = 'http://34.59.244.229'

  const executeCode = async () => {
    if (!code.trim()) return

    setIsExecuting(true)
    setResult(null)

    try {
      // Submit execution
      const response = await fetch(`${API_BASE}/v1/execute`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': 'Bearer demo-key-change-in-production'
        },
        body: JSON.stringify({
          code: code.trim(),
          timeout_seconds: 30
        })
      })

      if (!response.ok) {
        throw new Error(`Failed to submit code: ${response.statusText}`)
      }

      const { id } = await response.json()

      // Poll for results
      const pollResult = async () => {
        try {
          const statusResponse = await fetch(`${API_BASE}/v1/execute/${id}/status`, {
            headers: {
              'Authorization': 'Bearer demo-key-change-in-production'
            }
          })

          if (!statusResponse.ok) {
            throw new Error('Failed to get status')
          }

          const status = await statusResponse.json()
          
          if (status.status === 'completed' || status.status === 'failed' || status.status === 'timeout') {
            // Get full result
            const resultResponse = await fetch(`${API_BASE}/v1/execute/${id}/result`, {
              headers: {
                'Authorization': 'Bearer demo-key-change-in-production'
              }
            })

            if (resultResponse.ok) {
              const fullResult = await resultResponse.json()
              setResult(fullResult)
            } else {
              setResult(status)
            }
            setIsExecuting(false)
          } else {
            setResult(status)
            setTimeout(pollResult, 1000) // Poll every second
          }
        } catch (error) {
          console.error('Polling error:', error)
          setResult({
            id,
            status: 'failed',
            stderr: `Polling error: ${error}`,
            created_at: new Date().toISOString()
          })
          setIsExecuting(false)
        }
      }

      pollResult()
    } catch (error) {
      console.error('Execution error:', error)
      setResult({
        id: 'error',
        status: 'failed',
        stderr: `Execution error: ${error}`,
        created_at: new Date().toISOString()
      })
      setIsExecuting(false)
    }
  }

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'pending': return <Clock className="w-4 h-4 text-yellow-500" />
      case 'running': return <Zap className="w-4 h-4 text-blue-500 animate-pulse" />
      case 'completed': return <CheckCircle className="w-4 h-4 text-green-500" />
      case 'failed': return <XCircle className="w-4 h-4 text-red-500" />
      case 'timeout': return <XCircle className="w-4 h-4 text-orange-500" />
      default: return null
    }
  }

  const examples = [
    {
      name: "Data Processing",
      code: `# Data processing example
data = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]
print(f"Original data: {data}")

# Filter even numbers
evens = [x for x in data if x % 2 == 0]
print(f"Even numbers: {evens}")

# Calculate statistics
total = sum(data)
average = total / len(data)
print(f"Sum: {total}, Average: {average}")

# Generate squares
squares = [x**2 for x in data]
print(f"Squares: {squares}")`
    },
    {
      name: "Resource Test",
      code: `# Test resource limits
import time
import sys

print("Testing execution environment...")
print(f"Python version: {sys.version}")

# Memory usage test
data = []
for i in range(1000):
    data.append(f"Item {i}" * 100)

print(f"Created {len(data)} items in memory")

# CPU usage test
result = 0
for i in range(100000):
    result += i * i

print(f"CPU test result: {result}")
print("✅ Resource test completed!")`
    },
    {
      name: "Error Handling",
      code: `# Demonstrate error handling in sandbox
print("Testing error scenarios...")

try:
    # This will cause a division by zero error
    result = 10 / 0
except ZeroDivisionError as e:
    print(f"Caught error: {e}")

try:
    # This will cause a file not found error
    with open("/nonexistent/file.txt", "r") as f:
        content = f.read()
except FileNotFoundError as e:
    print(f"File error (expected): {e}")

print("✅ Error handling test completed!")`
    }
  ]

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-950 to-slate-900">
      {/* Header */}
      <header className="border-b border-slate-800 bg-slate-950/50 backdrop-blur-sm">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-between h-16">
            <div className="flex items-center">
              <Shield className="h-8 w-8 text-blue-500 mr-3" />
              <h1 className="text-xl font-bold text-white">Agent Sandbox</h1>
              <span className="ml-2 px-2 py-1 bg-blue-600/20 text-blue-400 text-xs font-medium rounded-full">
                v1.0.0
              </span>
            </div>
            <div className="flex items-center space-x-4">
              <div className="flex items-center space-x-2 text-sm text-slate-400">
                <Shield className="w-4 h-4" />
                <span>gVisor Isolated</span>
              </div>
              <div className="flex items-center space-x-2 text-sm text-slate-400">
                <Cpu className="w-4 h-4" />
                <span>0.5 CPU</span>
              </div>
              <div className="flex items-center space-x-2 text-sm text-slate-400">
                <HardDrive className="w-4 h-4" />
                <span>512MB RAM</span>
              </div>
            </div>
          </div>
        </div>
      </header>

      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Code Editor */}
          <div className="lg:col-span-2 space-y-6">
            <div className="card">
              <div className="flex items-center justify-between mb-4">
                <h2 className="text-lg font-semibold text-white">Python Code Editor</h2>
                <div className="flex space-x-2">
                  {examples.map((example, idx) => (
                    <button
                      key={idx}
                      onClick={() => setCode(example.code)}
                      className="text-xs bg-slate-700 hover:bg-slate-600 text-slate-300 px-3 py-1 rounded transition-colors"
                    >
                      {example.name}
                    </button>
                  ))}
                </div>
              </div>
              
              <div className="border border-slate-700 rounded-lg overflow-hidden">
                <Editor
                  height="400px"
                  defaultLanguage="python"
                  value={code}
                  onChange={(value) => setCode(value || '')}
                  theme="vs-dark"
                  options={{
                    fontSize: 14,
                    fontFamily: 'Monaco, Menlo, Ubuntu Mono, monospace',
                    minimap: { enabled: false },
                    scrollBeyondLastLine: false,
                    automaticLayout: true,
                    tabSize: 4,
                  }}
                  onMount={(editor) => {
                    editorRef.current = editor
                  }}
                />
              </div>

              <div className="flex items-center justify-between mt-4">
                <div className="text-sm text-slate-400">
                  Secure Python execution with resource limits
                </div>
                <button
                  onClick={executeCode}
                  disabled={isExecuting || !code.trim()}
                  className="btn-primary flex items-center space-x-2 disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <Play className="w-4 h-4" />
                  <span>{isExecuting ? 'Executing...' : 'Run Code'}</span>
                </button>
              </div>
            </div>

            {/* Results */}
            {result && (
              <div className="card">
                <div className="flex items-center justify-between mb-4">
                  <div className="flex items-center space-x-2">
                    <h3 className="text-lg font-semibold text-white">Execution Result</h3>
                    {getStatusIcon(result.status)}
                    <span className="capitalize text-sm font-medium">
                      {result.status}
                    </span>
                  </div>
                  {result.execution_time_ms && (
                    <span className="text-sm text-slate-400">
                      {result.execution_time_ms}ms
                    </span>
                  )}
                </div>

                {result.stdout && (
                  <div className="mb-4">
                    <h4 className="text-sm font-medium text-green-400 mb-2">Output:</h4>
                    <pre className="bg-slate-950 border border-slate-700 rounded-lg p-4 text-sm font-mono text-green-300 overflow-x-auto">
                      {result.stdout}
                    </pre>
                  </div>
                )}

                {result.stderr && (
                  <div>
                    <h4 className="text-sm font-medium text-red-400 mb-2">Errors:</h4>
                    <pre className="bg-slate-950 border border-red-900/50 rounded-lg p-4 text-sm font-mono text-red-300 overflow-x-auto">
                      {result.stderr}
                    </pre>
                  </div>
                )}

                {result.exit_code !== undefined && (
                  <div className="mt-4 text-sm text-slate-400">
                    Exit Code: <span className="font-mono">{result.exit_code}</span>
                  </div>
                )}
              </div>
            )}
          </div>

          {/* Sidebar */}
          <div className="space-y-6">
            {/* Security Info */}
            <div className="card">
              <h3 className="text-lg font-semibold text-white mb-4 flex items-center">
                <Shield className="w-5 h-5 mr-2 text-blue-500" />
                Security Features
              </h3>
              <div className="space-y-3 text-sm">
                <div className="flex items-center justify-between">
                  <span className="text-slate-300">Container Runtime</span>
                  <span className="font-mono text-green-400">gVisor</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-slate-300">Network Isolation</span>
                  <span className="font-mono text-green-400">Enabled</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-slate-300">Root Filesystem</span>
                  <span className="font-mono text-green-400">Read-only</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-slate-300">Execution Timeout</span>
                  <span className="font-mono text-yellow-400">30s</span>
                </div>
              </div>
            </div>

            {/* Resource Limits */}
            <div className="card">
              <h3 className="text-lg font-semibold text-white mb-4 flex items-center">
                <Cpu className="w-5 h-5 mr-2 text-purple-500" />
                Resource Limits
              </h3>
              <div className="space-y-3 text-sm">
                <div className="flex items-center justify-between">
                  <span className="text-slate-300">CPU</span>
                  <span className="font-mono text-blue-400">0.5 cores</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-slate-300">Memory</span>
                  <span className="font-mono text-blue-400">512 MB</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-slate-300">Storage</span>
                  <span className="font-mono text-blue-400">1 GB</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-slate-300">Network</span>
                  <span className="font-mono text-red-400">Denied</span>
                </div>
              </div>
            </div>

            {/* API Status */}
            <div className="card">
              <h3 className="text-lg font-semibold text-white mb-4">API Status</h3>
              <div className="flex items-center space-x-2">
                <div className="w-3 h-3 bg-green-500 rounded-full animate-pulse"></div>
                <span className="text-sm text-green-400">Connected</span>
              </div>
              <div className="mt-2 text-xs text-slate-500 font-mono">
                {API_BASE}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

export default App