# 🚇 Tunnel Server

A cloud-based tunnel server that exposes local services to the internet through WebSocket connections. This server acts as a bridge between public internet requests and local services running on agent machines.

## 🏗️ Architecture

```
Internet Request → Tunnel Server → WebSocket → Tunnel Agent → Local Service
```

The tunnel server:
- Manages WebSocket connections from tunnel agents
- Forwards HTTP requests to connected agents
- Handles agent reconnections automatically
- Provides health checks for monitoring

## 🚀 Quick Start

### Local Development

```bash
# Install dependencies
go mod tidy

# Build the server
go build -o server main.go

# Run the server
./server
```

### Environment Configuration

Copy `env.example` to `config.env` and modify the values:

```bash
cp env.example config.env
# Edit config.env with your settings
```

## 🔧 Configuration

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `SERVER_PORT` | Server port | 8080 | 8080 |
| `SERVER_HOST` | Server host | 0.0.0.0 | 0.0.0.0 |
| `LOG_LEVEL` | Log level | info | debug, info, warn, error |
| `DOMAIN_NAME` | Domain name | localhost | your-app.onrender.com |
| `USE_HTTPS` | Use HTTPS | false | true |
| `DEBUG_MODE` | Debug mode | false | true |
| `ENABLE_CORS` | Enable CORS | true | true |
| `ENABLE_AUTH` | Enable auth | false | true |
| `AUTH_TOKEN` | Auth token | "" | your-secret-token |
| `RATE_LIMIT_PER_MINUTE` | Rate limit | 100 | 1000 |

## 📡 API Endpoints

### Health Check
```
GET /health
```
Returns: `OK` - Used by Render for health monitoring

### WebSocket Connection
```
WS /agent/connect?id=<tunnel-id>
```
- Connects tunnel agents to the server
- `tunnel-id`: Unique identifier for the tunnel

### Tunnel Requests
```
GET/POST/PUT/DELETE /tunnel/<tunnel-id>/<path>
```
- Forwards requests to connected agents
- `tunnel-id`: Must match a connected agent
- `path`: Path to forward to local service

## 🚀 Deploy to Render

### Step 1: Create Web Service

1. Go to [Render Dashboard](https://dashboard.render.com)
2. Click "New +" → "Web Service"
3. Connect your GitHub repository
4. Configure the service:

**Basic Settings:**
- **Name**: `tunnel-server`
- **Environment**: `Go`
- **Plan**: `Free`

**Build & Deploy:**
- **Build Command**: `go mod tidy && go build -o app main.go`
- **Start Command**: `./app`

### Step 2: Environment Variables

Set these in Render dashboard:

```
SERVER_HOST=0.0.0.0
LOG_LEVEL=info
USE_HTTPS=true
DEBUG_MODE=false
ENABLE_CORS=true
ENABLE_AUTH=false
RATE_LIMIT_PER_MINUTE=100
```

### Step 3: Post-Deployment

After deployment, add:
```
DOMAIN_NAME=your-app-name.onrender.com
```

## 🧪 Testing

### Test Server Health
```bash
curl https://your-app.onrender.com/health
# Expected: OK
```

### Test Tunnel Endpoint (without agent)
```bash
curl https://your-app.onrender.com/tunnel/test/status
# Expected: Tunnel offline
```

### Test with Agent
1. Deploy tunnel-agent on your local machine
2. Connect agent to server
3. Test tunnel:
```bash
curl https://your-app.onrender.com/tunnel/test/
# Expected: Your local service content
```

## 📋 Features

- ✅ **WebSocket-based tunneling** - Real-time bidirectional communication
- ✅ **Environment-based configuration** - Easy deployment configuration
- ✅ **Health checks** - Render-compatible health monitoring
- ✅ **Automatic reconnection** - Handles agent disconnections gracefully
- ✅ **Request/response forwarding** - Full HTTP support
- ✅ **Base64 encoding** - Binary data support
- ✅ **Timeout handling** - 30-second request timeout
- ✅ **CORS support** - Cross-origin request handling

## 🔒 Security

### Current Implementation (Development)
- ❌ No authentication
- ❌ Basic rate limiting
- ❌ No input validation
- ❌ No audit logging

### Production Security (Future)
- ✅ JWT authentication
- ✅ Proper rate limiting
- ✅ Request validation
- ✅ Audit logging
- ✅ HTTPS only
- ✅ IP whitelisting

## 🚨 Troubleshooting

### Common Issues

1. **Build fails on Render:**
   - Check Go version compatibility
   - Verify all dependencies in go.mod
   - Check build logs in Render dashboard

2. **Service won't start:**
   - Check runtime logs in Render dashboard
   - Verify start command: `./app`
   - Ensure binary was built successfully

3. **WebSocket connection fails:**
   - Use `wss://` for HTTPS connections
   - Check firewall settings
   - Verify tunnel ID

### Debug Commands
```bash
# Check server health
curl https://your-app.onrender.com/health

# Test tunnel endpoint
curl https://your-app.onrender.com/tunnel/test/status

# Check agent status (from agent machine)
curl http://127.0.0.1:5050/status
```

## 📖 Usage with Tunnel Agent

This server works with the [tunnel-agent](https://github.com/yourusername/tunnel-agent) to provide end-to-end tunneling:

1. **Deploy this server** to Render
2. **Run tunnel-agent** on your local machine
3. **Agent connects** to server via WebSocket
4. **Public requests** are forwarded through the tunnel

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## 📄 License

This project is open source and available under the MIT License.