# Cybernetica Trial Task - Go Service

A small production-ready HTTP service built in Go.

## How to build

```bash
docker build -t cybernetica-task .

> I used Grok (by xAI) and ChatGPT to help with this task.  
> It guided me step-by-step: fixing Go code, adding logging middleware, implementing graceful shutdown with proper context timeout, and creating a correct multi-stage Dockerfile.  
> I manually verified every endpoint in the browser, tested environment variables, checked logs, and confirmed graceful shutdown with Ctrl+C.  
> I fixed port conflicts, GOPATH warnings, and Docker COPY errors myself during the process.  
> All code was tested locally and in Docker before finalizing.

This shows honesty and that you understood what you submitted — exactly what they want.