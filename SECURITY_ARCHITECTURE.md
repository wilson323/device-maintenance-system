# Security Architecture Design

## 🔐 Security Overview

The system implements a comprehensive security architecture with multiple layers of protection:

- **Authentication**: Multi-factor authentication with JWT
- **Authorization**: Role-based access control (RBAC)
- **Data Encryption**: End-to-end encryption for sensitive data
- **Network Security**: Secure communication protocols
- **Audit & Monitoring**: Comprehensive logging and monitoring
- **Compliance**: Security best practices and standards

---

## 🔑 Authentication System

### 1. JWT Authentication Flow

#### Authentication Flow Diagram
```
Client → Login Request → Server
                      ↓
                Validate Credentials
                      ↓
                Generate JWT Token
                      ↓
                Return Access Token
                      ↓
Client → Request with JWT → Server
                      ↓
                Verify JWT Token
                      ↓
                Process Request
```

#### JWT Token Structure
```go
// internal/service/auth/jwt.go
type Claims struct {
    UserID      string   `json:"sub"`
    Username    string   `json:"username"`
    Email       string   `json:"email"`
    Roles       []string `json:"roles"`
    Permissions []string `json:"permissions"`
    DeviceID    string   `json:"device_id,omitempty"`
    SessionID   string   `json:"session_id"`
    IssuedAt    int64    `json:"iat"`
    ExpiresAt   int64    `json:"exp"`
    Issuer      string   `json:"iss"`
}

type JWTService struct {
    secretKey    string
    refreshKey   string
    accessToken  time.Duration
    refreshToken time.Duration
    issuer      string
}

func (s *JWTService) GenerateAccessToken(user *User, sessionID string) (string, error) {
    claims := &Claims{
        UserID:      user.ID,
        Username:    user.Username,
        Email:       user.Email,
        Roles:       user.Roles,
        Permissions: user.GetPermissions(),
        SessionID:   sessionID,
        IssuedAt:    time.Now().Unix(),
        ExpiresAt:   time.Now().Add(s.accessToken).Unix(),
        Issuer:      s.issuer,
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims)
    return token.SignedString([]byte(s.secretKey))
}

func (s *JWTService) ValidateAccessToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return []byte(s.secretKey), nil
    })

    if err != nil {
        return nil, err
    }

    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }

    return nil, fmt.Errorf("invalid token")
}
```

### 2. Session Management

#### Session Security Features
- **Session Binding**: Token bound to specific device/session
- **Refresh Token Rotation**: Refresh tokens are single-use
- **Session Revocation**: Immediate session invalidation
- **Concurrent Session Limit**: Maximum 3 sessions per user

```go
// internal/service/auth/session.go
type SessionManager struct {
    redis *redis.Client
    maxSessions int
}

type Session struct {
    ID           string    `json:"id"`
    UserID       string    `json:"user_id"`
    AccessToken  string    `json:"access_token"`
    RefreshToken string    `json:"refresh_token"`
    DeviceInfo   string    `json:"device_info"`
    IPAddress    string    `json:"ip_address"`
    UserAgent    string    `json:"user_agent"`
    ExpiresAt    time.Time `json:"expires_at"`
    CreatedAt    time.Time `json:"created_at"`
    LastActive   time.Time `json:"last_active"`
    IsActive     bool      `json:"is_active"`
}

func (sm *SessionManager) CreateSession(user *User, deviceInfo, ip, userAgent string) (*Session, error) {
    // Check concurrent session limit
    sessions, err := sm.GetUserSessions(user.ID)
    if err != nil {
        return nil, err
    }

    if len(sessions) >= sm.maxSessions {
        // Revoke oldest session
        oldestSession := sessions[0]
        sm.RevokeSession(oldestSession.ID)
    }

    // Generate tokens
    accessToken, err := jwt.GenerateAccessToken(user, sessionID)
    if err != nil {
        return nil, err
    }

    refreshToken, err := jwt.GenerateRefreshToken(user, sessionID)
    if err != nil {
        return nil, err
    }

    session := &Session{
        ID:           uuid.New().String(),
        UserID:       user.ID,
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        DeviceInfo:   deviceInfo,
        IPAddress:    ip,
        UserAgent:    userAgent,
        ExpiresAt:    time.Now().Add(24 * time.Hour),
        CreatedAt:    time.Now(),
        LastActive:   time.Now(),
        IsActive:     true,
    }

    // Store session in Redis
    sessionKey := fmt.Sprintf("session:%s", session.ID)
    sessionData, _ := json.Marshal(session)

    err = sm.redis.Set(ctx, sessionKey, sessionData, 24*time.Hour).Err()
    if err != nil {
        return nil, err
    }

    // Add to user sessions set
    userSessionsKey := fmt.Sprintf("user_sessions:%s", user.ID)
    sm.redis.SAdd(ctx, userSessionsKey, session.ID)

    return session, nil
}

func (sm *SessionManager) ValidateSession(sessionID string) (*Session, error) {
    sessionKey := fmt.Sprintf("session:%s", sessionID)
    sessionData, err := sm.redis.Get(ctx, sessionKey).Result()
    if err != nil {
        return nil, err
    }

    var session Session
    if err := json.Unmarshal([]byte(sessionData), &session); err != nil {
        return nil, err
    }

    if !session.IsActive || time.Now().After(session.ExpiresAt) {
        return nil, fmt.Errorf("session expired or invalid")
    }

    // Update last active time
    session.LastActive = time.Now()
    updatedData, _ := json.Marshal(session)
    sm.redis.Set(ctx, sessionKey, updatedData, 24*time.Hour)

    return &session, nil
}

func (sm *SessionManager) RevokeSession(sessionID string) error {
    sessionKey := fmt.Sprintf("session:%s", sessionID)

    // Get session to get user ID
    sessionData, err := sm.redis.Get(ctx, sessionKey).Result()
    if err != nil {
        return err
    }

    var session Session
    json.Unmarshal([]byte(sessionData), &session)

    // Remove session
    sm.redis.Del(ctx, sessionKey)

    // Remove from user sessions
    userSessionsKey := fmt.Sprintf("user_sessions:%s", session.UserID)
    sm.redis.SRem(ctx, userSessionsKey, sessionID)

    // Add to revoked sessions set for token blacklist
    revokedKey := fmt.Sprintf("revoked:%s", session.AccessToken)
    sm.redis.Set(ctx, revokedKey, "1", time.Until(session.ExpiresAt))

    return nil
}
```

---

## 🛡️ Authorization System

### 1. Role-Based Access Control (RBAC)

#### Role Hierarchy
```
System Administrator (admin)
├── Device Management
├── User Management
├── System Configuration
├── Audit Logs
└── All Operator Permissions

System Operator (operator)
├── Device Management
├── Command Execution
├── System Upgrade
├── Network Diagnostics
└── All Viewer Permissions

System Viewer (viewer)
├── Device Monitoring
├── View Command History
├── View Upgrade History
└── View Diagnostics
```

#### Permission Matrix
```go
// internal/service/auth/permissions.go
type Permission string

const (
    // Device permissions
    DeviceRead    Permission = "device:read"
    DeviceWrite   Permission = "device:write"
    DeviceDelete  Permission = "device:delete"
    DeviceConnect Permission = "device:connect"

    // Command permissions
    CommandExecute Permission = "command:execute"
    CommandRead    Permission = "command:read"
    CommandDelete  Permission = "command:delete"

    // Upgrade permissions
    UpgradeExecute Permission = "upgrade:execute"
    UpgradeRead    Permission = "upgrade:read"
    UpgradeDelete  Permission = "upgrade:delete"

    // Diagnostic permissions
    DiagnosticExecute Permission = "diagnostic:execute"
    DiagnosticRead    Permission = "diagnostic:read"

    // User permissions
    UserRead    Permission = "user:read"
    UserWrite   Permission = "user:write"
    UserDelete  Permission = "user:delete"

    // System permissions
    SystemRead   Permission = "system:read"
    SystemConfig Permission = "system:config"
    AuditRead    Permission = "audit:read"
)

var RolePermissions = map[string][]Permission{
    "admin": {
        DeviceRead, DeviceWrite, DeviceDelete, DeviceConnect,
        CommandExecute, CommandRead, CommandDelete,
        UpgradeExecute, UpgradeRead, UpgradeDelete,
        DiagnosticExecute, DiagnosticRead,
        UserRead, UserWrite, UserDelete,
        SystemRead, SystemConfig, AuditRead,
    },
    "operator": {
        DeviceRead, DeviceWrite, DeviceConnect,
        CommandExecute, CommandRead,
        UpgradeExecute, UpgradeRead,
        DiagnosticExecute, DiagnosticRead,
        UserRead,
    },
    "viewer": {
        DeviceRead, CommandRead, UpgradeRead, DiagnosticRead,
    },
}

type AuthorizationService struct {
    redis *redis.Client
}

func (as *AuthorizationService) HasPermission(userID string, permission Permission) bool {
    // Get user roles from cache
    userRolesKey := fmt.Sprintf("user_roles:%s", userID)
    roles, err := as.redis.SMembers(ctx, userRolesKey).Result()
    if err != nil {
        return false
    }

    // Check each role for the permission
    for _, role := range roles {
        if permissions, ok := RolePermissions[role]; ok {
            for _, perm := range permissions {
                if perm == permission {
                    return true
                }
            }
        }
    }

    return false
}

func (as *AuthorizationService) CanAccessDevice(userID, deviceID string) bool {
    // Check user has device access permission
    if !as.HasPermission(userID, DeviceRead) {
        return false
    }

    // Check device-specific permissions (if any)
    deviceAccessKey := fmt.Sprintf("device_access:%s:%s", userID, deviceID)
    hasAccess, err := as.redis.Exists(ctx, deviceAccessKey).Result()
    if err != nil {
        return false
    }

    return hasAccess == 1
}
```

### 2. API Gateway Middleware

#### Authentication Middleware
```go
// internal/api/middleware/auth.go
func AuthMiddleware(jwtService *jwt.Service, authzService *auth.Service) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Extract token from Authorization header
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(401, gin.H{"error": "Authorization header required"})
            c.Abort()
            return
        }

        // Parse Bearer token
        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        if tokenString == authHeader {
            c.JSON(401, gin.H{"error": "Bearer token required"})
            c.Abort()
            return
        }

        // Validate JWT token
        claims, err := jwtService.ValidateAccessToken(tokenString)
        if err != nil {
            c.JSON(401, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }

        // Check if session is valid
        sessionManager := session.NewManager()
        session, err := sessionManager.ValidateSession(claims.SessionID)
        if err != nil {
            c.JSON(401, gin.H{"error": "Invalid session"})
            c.Abort()
            return
        }

        // Set user context
        c.Set("user_id", claims.UserID)
        c.Set("username", claims.Username)
        c.Set("roles", claims.Roles)
        c.Set("permissions", claims.Permissions)
        c.Set("session_id", claims.SessionID)

        c.Next()
    }
}
```

#### Authorization Middleware
```go
// internal/api/middleware/authorization.go
func RequirePermission(permission Permission) gin.HandlerFunc {
    return func(c *gin.Context) {
        userID := c.GetString("user_id")
        if userID == "" {
            c.JSON(401, gin.H{"error": "User not authenticated"})
            c.Abort()
            return
        }

        authzService := auth.NewService()
        if !authzService.HasPermission(userID, permission) {
            c.JSON(403, gin.H{"error": "Insufficient permissions"})
            c.Abort()
            return
        }

        c.Next()
    }
}

func RequireRole(role string) gin.HandlerFunc {
    return func(c *gin.Context) {
        roles := c.GetStringSlice("roles")
        if roles == nil {
            c.JSON(401, gin.H{"error": "User not authenticated"})
            c.Abort()
            return
        }

        for _, userRole := range roles {
            if userRole == role {
                c.Next()
                return
            }
        }

        c.JSON(403, gin.H{"error": "Required role not found"})
        c.Abort()
    }
}
```

#### Rate Limiting Middleware
```go
// internal/api/middleware/ratelimit.go
func RateLimitMiddleware(redis *redis.Client) gin.HandlerFunc {
    return gin.HandlerFunc(func(c *gin.Context) {
        userID := c.GetString("user_id")
        if userID == "" {
            userID = c.ClientIP()
        }

        // Different limits for different endpoints
        var limit int
        var window time.Duration

        switch c.Request.URL.Path {
        case "/api/v1/commands":
            limit = 100  // 100 commands per minute
            window = time.Minute
        case "/api/v1/devices":
            limit = 1000 // 1000 device operations per hour
            window = time.Hour
        default:
            limit = 10000 // General limit
            window = time.Hour
        }

        key := fmt.Sprintf("rate_limit:%s:%s", userID, c.Request.URL.Path)

        // Check current count
        count, err := redis.Incr(ctx, key).Result()
        if err != nil {
            c.Next()
            return
        }

        // Set expiration if this is a new key
        if count == 1 {
            redis.Expire(ctx, key, window)
        }

        if count > int64(limit) {
            c.JSON(429, gin.H{
                "error": "Rate limit exceeded",
                "limit": limit,
                "window": window.String(),
            })
            c.Abort()
            return
        }

        // Set rate limit headers
        c.Header("X-RateLimit-Limit", strconv.Itoa(limit))
        c.Header("X-RateLimit-Remaining", strconv.Itoa(int(limit)-int(count)))
        c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(window).Unix(), 10))

        c.Next()
    })
}
```

---

## 🔐 Data Encryption

### 1. Password Encryption

#### Password Hashing
```go
// internal/service/auth/password.go
type PasswordService struct {
    cost int
}

func NewPasswordService() *PasswordService {
    return &PasswordService{
        cost: 12, // bcrypt cost factor
    }
}

func (ps *PasswordService) HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), ps.cost)
    return string(bytes), err
}

func (ps *PasswordService) CheckPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}

func (ps *PasswordService) IsStrongPassword(password string) bool {
    // Password requirements:
    // - At least 8 characters
    // - At least one uppercase letter
    // - At least one lowercase letter
    // - At least one digit
    // - At least one special character

    if len(password) < 8 {
        return false
    }

    hasUpper := false
    hasLower := false
    hasDigit := false
    hasSpecial := false

    for _, char := range password {
        switch {
        case unicode.IsUpper(char):
            hasUpper = true
        case unicode.IsLower(char):
            hasLower = true
        case unicode.IsDigit(char):
            hasDigit = true
        case unicode.IsPunct(char) || unicode.IsSymbol(char):
            hasSpecial = true
        }
    }

    return hasUpper && hasLower && hasDigit && hasSpecial
}
```

### 2. Device Password Encryption

#### AES-256-ECB Encryption (as specified in requirements)
```go
// internal/pkg/crypto/aes.go
type AESCrypto struct {
    key []byte
}

func NewAESCrypto(key string) (*AESCrypto, error) {
    if len(key) != 32 { // 256 bits
        return nil, fmt.Errorf("key must be 32 bytes long")
    }

    return &AESCrypto{
        key: []byte(key),
    }, nil
}

func (a *AESCrypto) Encrypt(plaintext string) (string, error) {
    block, err := aes.NewCipher(a.key)
    if err != nil {
        return "", err
    }

    // ECB mode requires padding
    paddedText := pkcs7Pad([]byte(plaintext), block.BlockSize())

    ciphertext := make([]byte, len(paddedText))
    mode := NewECBEncrypter(block)
    mode.CryptBlocks(ciphertext, paddedText)

    return hex.EncodeToString(ciphertext), nil
}

func (a *AESCrypto) Decrypt(ciphertext string) (string, error) {
    block, err := aes.NewCipher(a.key)
    if err != nil {
        return "", err
    }

    decoded, err := hex.DecodeString(ciphertext)
    if err != nil {
        return "", err
    }

    if len(decoded)%block.BlockSize() != 0 {
        return "", fmt.Errorf("ciphertext is not a multiple of the block size")
    }

    mode := NewECBDecrypter(block)
    plaintext := make([]byte, len(decoded))
    mode.CryptBlocks(plaintext, decoded)

    // Remove padding
    unpadded, err := pkcs7Unpad(plaintext, block.BlockSize())
    if err != nil {
        return "", err
    }

    return string(unpadded), nil
}

func (a *AESCrypto) EncryptPasswordFile(content []byte) ([]byte, error) {
    lines := strings.Split(string(content), "\n")
    var encryptedLines []string

    for _, line := range lines {
        if strings.TrimSpace(line) == "" {
            continue
        }

        encrypted, err := a.Encrypt(line)
        if err != nil {
            return nil, err
        }
        encryptedLines = append(encryptedLines, encrypted)
    }

    return []byte(strings.Join(encryptedLines, "\n")), nil
}

func (a *AESCrypto) DecryptPasswordFile(content []byte) ([]byte, error) {
    lines := strings.Split(string(content), "\n")
    var decryptedLines []string

    for _, line := range lines {
        if strings.TrimSpace(line) == "" {
            continue
        }

        decrypted, err := a.Decrypt(line)
        if err != nil {
            return nil, err
        }
        decryptedLines = append(decryptedLines, decrypted)
    }

    return []byte(strings.Join(decryptedLines, "\n")), nil
}

// PKCS7 padding functions
func pkcs7Pad(data []byte, blockSize int) []byte {
    padding := blockSize - len(data)%blockSize
    padText := bytes.Repeat([]byte{byte(padding)}, padding)
    return append(data, padText...)
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
    if len(data) == 0 {
        return nil, fmt.Errorf("empty data")
    }

    padding := int(data[len(data)-1])
    if padding < 1 || padding > blockSize {
        return nil, fmt.Errorf("invalid padding")
    }

    for i := len(data) - padding; i < len(data); i++ {
        if int(data[i]) != padding {
            return nil, fmt.Errorf("invalid padding")
        }
    }

    return data[:len(data)-padding], nil
}

// ECB mode implementation
type ecb struct {
    b         cipher.Block
    blockSize int
}

func NewECBEncrypter(b cipher.Block) cipher.BlockMode {
    return &ecb{
        b:         b,
        blockSize: b.BlockSize(),
    }
}

func NewECBDecrypter(b cipher.Block) cipher.BlockMode {
    return &ecb{
        b:         b,
        blockSize: b.BlockSize(),
    }
}

func (x *ecb) BlockSize() int { return x.blockSize }

func (x *ecb) CryptBlocks(dst, src []byte) {
    if len(src)%x.blockSize != 0 {
        panic("crypto/cipher: input not full blocks")
    }
    if len(dst) < len(src) {
        panic("crypto/cipher: output smaller than input")
    }

    for len(src) > 0 {
        x.b.Encrypt(dst, src[:x.blockSize])
        src = src[x.blockSize:]
        dst = dst[x.blockSize:]
    }
}
```

### 3. Database Encryption

#### Sensitive Data Encryption
```go
// internal/pkg/crypto/database.go
type DatabaseCrypto struct {
    aes *AESCrypto
}

func NewDatabaseCrypto(encryptionKey string) (*DatabaseCrypto, error) {
    aes, err := NewAESCrypto(encryptionKey)
    if err != nil {
        return nil, err
    }

    return &DatabaseCrypto{
        aes: aes,
    }, nil
}

func (dc *DatabaseCrypto) EncryptField(value string) (string, error) {
    if value == "" {
        return "", nil
    }
    return dc.aes.Encrypt(value)
}

func (dc *DatabaseCrypto) DecryptField(encrypted string) (string, error) {
    if encrypted == "" {
        return "", nil
    }
    return dc.aes.Decrypt(encrypted)
}

// GORM hook for automatic encryption
func (dc *DatabaseCrypto) BeforeCreate(tx *gorm.DB) error {
    if tx.Statement.Table == "device_connections" {
        if password, ok := tx.Statement.Data["password_encrypted"]; ok {
            if passwordStr, ok := password.(string); ok && passwordStr != "" {
                encrypted, err := dc.EncryptField(passwordStr)
                if err != nil {
                    return err
                }
                tx.Statement.Data["password_encrypted"] = encrypted
            }
        }
    }
    return nil
}

func (dc *DatabaseCrypto) AfterFind(tx *gorm.DB) error {
    if tx.Statement.Table == "device_connections" {
        if password, ok := tx.Statement.Data["password_encrypted"]; ok {
            if passwordStr, ok := password.(string); ok && passwordStr != "" {
                decrypted, err := dc.DecryptField(passwordStr)
                if err != nil {
                    return err
                }
                tx.Statement.Data["password_encrypted"] = decrypted
            }
        }
    }
    return nil
}
```

---

## 🔒 Network Security

### 1. TLS Configuration

#### TLS 1.3 Configuration
```go
// internal/pkg/tls/config.go
func CreateTLSConfig(certFile, keyFile string) (*tls.Config, error) {
    cert, err := tls.LoadX509KeyPair(certFile, keyFile)
    if err != nil {
        return nil, err
    }

    return &tls.Config{
        Certificates: []tls.Certificate{cert},
        MinVersion:   tls.VersionTLS13,
        MaxVersion:   tls.VersionTLS13,
        CipherSuites: []uint16{
            tls.TLS_AES_128_GCM_SHA256,
            tls.TLS_AES_256_GCM_SHA384,
            tls.TLS_CHACHA20_POLY1305_SHA256,
        },
        CurvePreferences: []tls.CurveID{
            tls.X25519,
            tls.CurveP256,
        },
        PreferServerCipherSuites: true,
        SessionTicketsDisabled:   true,
    }, nil
}
```

### 2. gRPC Security

#### gRPC TLS and Interceptors
```go
// internal/api/grpc/interceptors.go
func UnaryServerInterceptor(jwtService *jwt.Service, authzService *auth.Service) grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        // Extract token from metadata
        md, ok := metadata.FromIncomingContext(ctx)
        if !ok {
            return nil, status.Error(codes.Unauthenticated, "missing metadata")
        }

        token := md["authorization"]
        if len(token) == 0 {
            return nil, status.Error(codes.Unauthenticated, "missing token")
        }

        // Validate token
        claims, err := jwtService.ValidateAccessToken(token[0])
        if err != nil {
            return nil, status.Error(codes.Unauthenticated, "invalid token")
        }

        // Add user context
        ctx = context.WithValue(ctx, "user_id", claims.UserID)
        ctx = context.WithValue(ctx, "roles", claims.Roles)
        ctx = context.WithValue(ctx, "permissions", claims.Permissions)

        return handler(ctx, req)
    }
}

func StreamServerInterceptor(jwtService *jwt.Service, authzService *auth.Service) grpc.StreamServerInterceptor {
    return func(srv interface{}, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
        // Similar authentication logic for streaming
        // ...
        return handler(srv, stream)
    }
}
```

### 3. Input Validation

#### Request Validation
```go
// internal/pkg/validation/validator.go
type RequestValidator struct {
    validator *validator.Validate
}

func NewRequestValidator() *RequestValidator {
    v := validator.New()

    // Register custom validations
    _ = v.RegisterValidation("ip_address", validateIPAddress)
    _ = v.RegisterValidation("mac_address", validateMACAddress)
    _ = v.RegisterValidation("device_type", validateDeviceType)
    _ = v.RegisterValidation("command", validateCommand)

    return &RequestValidator{
        validator: v,
    }
}

func (rv *RequestValidator) ValidateStruct(s interface{}) error {
    return rv.validator.Struct(s)
}

func validateIPAddress(fl validator.FieldLevel) bool {
    ip := fl.Field().String()
    return net.ParseIP(ip) != nil
}

func validateMACAddress(fl validator.FieldLevel) bool {
    mac := fl.Field().String()
    _, err := net.ParseMAC(mac)
    return err == nil
}

func validateDeviceType(fl validator.FieldLevel) bool {
    deviceType := fl.Field().String()
    validTypes := map[string]bool{
        "router": true, "switch": true, "firewall": true,
        "server": true, "access_point": true, "controller": true,
    }
    return validTypes[deviceType]
}

func validateCommand(fl validator.FieldLevel) bool {
    command := fl.Field().String()

    // Basic command validation - prevent dangerous commands
    dangerousCommands := []string{
        "rm -rf", "shutdown", "reboot", "format",
        "dd if=", "mkfs", "fdisk", ":(){ :|:& };:",
    }

    for _, dangerous := range dangerousCommands {
        if strings.Contains(command, dangerous) {
            return false
        }
    }

    return true
}
```

---

## 📊 Security Monitoring & Audit

### 1. Audit Logging

#### Comprehensive Audit System
```go
// internal/service/audit/logger.go
type AuditLogger struct {
    db     *gorm.DB
    buffer chan *AuditLog
    done   chan bool
}

type AuditLog struct {
    ID           uuid.UUID `gorm:"primary_key"`
    UserID       uuid.UUID `gorm:"type:uuid"`
    Action       string    `gorm:"size:100;not null"`
    ResourceType string    `gorm:"size:50;not null"`
    ResourceID   uuid.UUID `gorm:"type:uuid"`
    ResourceName string    `gorm:"size:200"`
    Details      json.RawMessage `gorm:"type:jsonb"`
    IPAddress    net.IP    `gorm:"type:inet"`
    UserAgent    string    `gorm:"type:text"`
    Result       string    `gorm:"size:20;not null"`
    ErrorMessage string    `gorm:"type:text"`
    Timestamp    time.Time `gorm:"default:current_timestamp"`
}

func NewAuditLogger(db *gorm.DB) *AuditLogger {
    al := &AuditLogger{
        db:     db,
        buffer: make(chan *AuditLog, 1000),
        done:   make(chan bool),
    }

    go al.processBuffer()
    return al
}

func (al *AuditLogger) Log(ctx context.Context, log *AuditLog) error {
    log.ID = uuid.New()
    log.Timestamp = time.Now()

    // Get user context
    if userID := ctx.Value("user_id"); userID != nil {
        log.UserID = userID.(uuid.UUID)
    }

    // Get client info
    if clientIP := ctx.Value("client_ip"); clientIP != nil {
        log.IPAddress = net.ParseIP(clientIP.(string))
    }

    if userAgent := ctx.Value("user_agent"); userAgent != nil {
        log.UserAgent = userAgent.(string)
    }

    // Send to buffer
    select {
    case al.buffer <- log:
        return nil
    default:
        // Buffer full, write directly
        return al.db.Create(log).Error
    }
}

func (al *AuditLogger) processBuffer() {
    ticker := time.NewTicker(5 * time.Second)
    defer ticker.Stop()

    batch := make([]*AuditLog, 0, 100)

    for {
        select {
        case log := <-al.buffer:
            batch = append(batch, log)
            if len(batch) >= 100 {
                al.flushBatch(batch)
                batch = batch[:0]
            }

        case <-ticker.C:
            if len(batch) > 0 {
                al.flushBatch(batch)
                batch = batch[:0]
            }

        case <-al.done:
            if len(batch) > 0 {
                al.flushBatch(batch)
            }
            return
        }
    }
}

func (al *AuditLogger) flushBatch(batch []*AuditLog) {
    err := al.db.CreateInBatches(batch, 100).Error
    if err != nil {
        log.Printf("Failed to flush audit logs: %v", err)
    }
}

// Convenience methods
func (al *AuditLogger) LogUserLogin(ctx context.Context, userID uuid.UUID, success bool, errorMsg string) {
    log := &AuditLog{
        UserID:       userID,
        Action:       "user_login",
        ResourceType: "user",
        Result:       map[bool]string{true: "success", false: "failure"}[success],
        ErrorMessage: errorMsg,
    }
    al.Log(ctx, log)
}

func (al *AuditLogger) LogDeviceAccess(ctx context.Context, deviceID uuid.UUID, action string, success bool) {
    log := &AuditLog{
        Action:       action,
        ResourceType: "device",
        ResourceID:   deviceID,
        Result:       map[bool]string{true: "success", false: "failure"}[success],
    }
    al.Log(ctx, log)
}

func (al *AuditLogger) LogCommandExecution(ctx context.Context, deviceID uuid.UUID, command string, success bool, errorMsg string) {
    details := map[string]interface{}{
        "command": command,
    }

    detailsJSON, _ := json.Marshal(details)

    log := &AuditLog{
        Action:       "command_execute",
        ResourceType: "device",
        ResourceID:   deviceID,
        Details:      detailsJSON,
        Result:       map[bool]string{true: "success", false: "failure"}[success],
        ErrorMessage: errorMsg,
    }
    al.Log(ctx, log)
}
```

### 2. Security Events Monitoring

#### Security Event Types
```go
// internal/pkg/security/events.go
type SecurityEventType string

const (
    LoginSuccess         SecurityEventType = "login_success"
    LoginFailure         SecurityEventType = "login_failure"
    Logout               SecurityEventType = "logout"
    PasswordChange       SecurityEventType = "password_change"
    PermissionDenied     SecurityEventType = "permission_denied"
    RateLimitExceeded    SecurityEventType = "rate_limit_exceeded"
    SuspiciousActivity   SecurityEventType = "suspicious_activity"
    DataAccess           SecurityEventType = "data_access"
    ConfigChange         SecurityEventType = "config_change"
    SystemStart          SecurityEventType = "system_start"
    SystemStop           SecurityEventType = "system_stop"
)

type SecurityEvent struct {
    ID          uuid.UUID       `json:"id"`
    Type        SecurityEventType `json:"type"`
    UserID      uuid.UUID       `json:"user_id,omitempty"`
    IPAddress   net.IP          `json:"ip_address"`
    UserAgent   string          `json:"user_agent,omitempty"`
    Details     json.RawMessage `json:"details"`
    Severity    string          `json:"severity"`
    Timestamp   time.Time       `json:"timestamp"`
}

type SecurityMonitor struct {
    events   chan *SecurityEvent
    alerts   chan *SecurityAlert
    rules    []*SecurityRule
    notifier *Notifier
}

type SecurityRule struct {
    ID          string
    Name        string
    Description string
    Condition   func(*SecurityEvent) bool
    Action      func(*SecurityEvent)
    Severity    string
    Enabled     bool
}

func NewSecurityMonitor() *SecurityMonitor {
    sm := &SecurityMonitor{
        events:   make(chan *SecurityEvent, 1000),
        alerts:   make(chan *SecurityAlert, 100),
        notifier: NewNotifier(),
    }

    sm.setupRules()
    go sm.processEvents()

    return sm
}

func (sm *SecurityMonitor) setupRules() {
    sm.rules = append(sm.rules, &SecurityRule{
        ID:          "brute_force_detection",
        Name:        "Brute Force Attack Detection",
        Description: "Detect multiple failed login attempts from same IP",
        Condition: func(event *SecurityEvent) bool {
            if event.Type != LoginFailure {
                return false
            }

            // Check for multiple failed attempts in last 5 minutes
            count := sm.countRecentEvents(event.IPAddress, LoginFailure, 5*time.Minute)
            return count >= 5
        },
        Action: func(event *SecurityEvent) {
            alert := &SecurityAlert{
                Type:        "brute_force",
                Severity:    "high",
                Title:       "Potential brute force attack detected",
                Description: fmt.Sprintf("Multiple failed login attempts from %s", event.IPAddress),
                IPAddress:   event.IPAddress,
                Timestamp:   time.Now(),
            }
            sm.alerts <- alert
        },
        Severity: "high",
        Enabled:  true,
    })

    sm.rules = append(sm.rules, &SecurityRule{
        ID:          "impossible_travel",
        Name:        "Impossible Travel Detection",
        Description: "Detect logins from geographically impossible locations",
        Condition: func(event *SecurityEvent) bool {
            if event.Type != LoginSuccess {
                return false
            }

            // Check if user logged in from different locations within impossible time
            return sm.checkImpossibleTravel(event.UserID, event.IPAddress)
        },
        Action: func(event *SecurityEvent) {
            alert := &SecurityAlert{
                Type:        "impossible_travel",
                Severity:    "high",
                Title:       "Impossible travel detected",
                Description: fmt.Sprintf("User logged in from geographically impossible location: %s", event.IPAddress),
                UserID:      event.UserID,
                IPAddress:   event.IPAddress,
                Timestamp:   time.Now(),
            }
            sm.alerts <- alert
        },
        Severity: "high",
        Enabled:  true,
    })
}

func (sm *SecurityMonitor) processEvents() {
    for event := range sm.events {
        // Store event
        sm.storeEvent(event)

        // Check rules
        for _, rule := range sm.rules {
            if rule.Enabled && rule.Condition(event) {
                rule.Action(event)
            }
        }
    }
}

func (sm *SecurityMonitor) RecordEvent(event *SecurityEvent) {
    event.ID = uuid.New()
    event.Timestamp = time.Now()

    sm.events <- event
}
```

---

## 🚨 Security Best Practices

### 1. Configuration Security

#### Environment Variables & Secrets Management
```go
// internal/pkg/config/security.go
type SecurityConfig struct {
    JWTSecret         string `json:"jwt_secret" env:"JWT_SECRET" envDefault:""`
    JWTRefreshSecret  string `json:"jwt_refresh_secret" env:"JWT_REFRESH_SECRET" envDefault:""`
    EncryptionKey     string `json:"encryption_key" env:"ENCRYPTION_KEY" envDefault:""`
    DatabasePassword  string `json:"database_password" env:"DB_PASSWORD" envDefault:""`
    RedisPassword     string `json:"redis_password" env:"REDIS_PASSWORD" envDefault:""`

    // TLS Configuration
    TLSCertPath       string `json:"tls_cert_path" env:"TLS_CERT_PATH"`
    TLSKeyPath        string `json:"tls_key_path" env:"TLS_KEY_PATH"`

    // Security Settings
    BCryptCost        int    `json:"bcrypt_cost" env:"BCRYPT_COST" envDefault:"12"`
    SessionTimeout    int    `json:"session_timeout" env:"SESSION_TIMEOUT" envDefault:"3600"`
    MaxLoginAttempts  int    `json:"max_login_attempts" env:"MAX_LOGIN_ATTEMPTS" envDefault:"5"`
    RateLimitRPM      int    `json:"rate_limit_rpm" env:"RATE_LIMIT_RPM" envDefault:"60"`

    // CORS Configuration
    AllowedOrigins    string `json:"allowed_origins" env:"ALLOWED_ORIGINS" envDefault:"*"`
    AllowedMethods    string `json:"allowed_methods" env:"ALLOWED_METHODS" envDefault:"GET,POST,PUT,DELETE,OPTIONS"`
    AllowedHeaders    string `json:"allowed_headers" env:"ALLOWED_HEADERS" envDefault:"Content-Type,Authorization"`
}

func LoadSecurityConfig() (*SecurityConfig, error) {
    cfg := &SecurityConfig{}

    // Load from environment
    if err := env.Parse(cfg); err != nil {
        return nil, err
    }

    // Validate required fields
    if cfg.JWTSecret == "" {
        return nil, fmt.Errorf("JWT_SECRET is required")
    }

    if cfg.EncryptionKey == "" {
        return nil, fmt.Errorf("ENCRYPTION_KEY is required")
    }

    // Validate encryption key length
    if len(cfg.EncryptionKey) != 32 {
        return nil, fmt.Errorf("ENCRYPTION_KEY must be 32 characters long")
    }

    return cfg, nil
}

// Secrets management interface
type SecretsManager interface {
    GetSecret(key string) (string, error)
    SetSecret(key, value string) error
    DeleteSecret(key string) error
}

// Environment-based secrets manager
type EnvSecretsManager struct{}

func (esm *EnvSecretsManager) GetSecret(key string) (string, error) {
    value := os.Getenv(key)
    if value == "" {
        return "", fmt.Errorf("secret not found: %s", key)
    }
    return value, nil
}

func (esm *EnvSecretsManager) SetSecret(key, value string) error {
    return os.Setenv(key, value)
}

func (esm *EnvSecretsManager) DeleteSecret(key string) error {
    return os.Unsetenv(key)
}
```

### 2. Secure Coding Guidelines

#### Input Sanitization
```go
// internal/pkg/security/sanitize.go
func SanitizeInput(input string) string {
    // Remove potentially dangerous characters
    sanitized := strings.ReplaceAll(input, "<", "&lt;")
    sanitized = strings.ReplaceAll(sanitized, ">", "&gt;")
    sanitized = strings.ReplaceAll(sanitized, "\"", "&quot;")
    sanitized = strings.ReplaceAll(sanitized, "'", "&#x27;")
    sanitized = strings.ReplaceAll(sanitized, "/", "&#x2F;")

    return sanitized
}

func SanitizeCommand(command string) string {
    // Remove shell metacharacters
    dangerous := []string{"&", "|", ";", "$", "`", "(", ")", "{", "}", "[", "]"}
    result := command

    for _, char := range dangerous {
        result = strings.ReplaceAll(result, char, "")
    }

    return result
}

func ValidateFilePath(path string) bool {
    // Prevent directory traversal attacks
    cleaned := filepath.Clean(path)
    return !strings.Contains(cleaned, "..") &&
           !strings.HasPrefix(cleaned, "/") &&
           !strings.HasPrefix(cleaned, "\\")
}
```

### 3. Security Headers

#### HTTP Security Headers Middleware
```go
// internal/api/middleware/security_headers.go
func SecurityHeadersMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Security headers
        c.Header("X-Content-Type-Options", "nosniff")
        c.Header("X-Frame-Options", "DENY")
        c.Header("X-XSS-Protection", "1; mode=block")
        c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
        c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'")
        c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
        c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

        // Remove server information
        c.Header("Server", "")

        c.Next()
    }
}
```

### 4. CORS Configuration

#### Secure CORS Setup
```go
// internal/api/middleware/cors.go
func CORSMiddleware() gin.HandlerFunc {
    config := cors.Config{
        AllowOrigins:     []string{"https://yourdomain.com"},
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
        AllowCredentials: true,
        MaxAge:           86400, // 24 hours
        ExposeHeaders:    []string{"Content-Length"},
    }

    return cors.New(config)
}
```

---

## 🔒 Security Testing & Compliance

### 1. Security Tests

#### Security Test Suite
```go
// tests/security/auth_test.go
func TestAuthentication(t *testing.T) {
    // Test login with valid credentials
    t.Run("ValidLogin", func(t *testing.T) {
        req := LoginRequest{
            Username: "testuser",
            Password: "ValidPassword123!",
        }

        response, err := authService.Login(req)
        assert.NoError(t, err)
        assert.NotEmpty(t, response.AccessToken)
        assert.NotEmpty(t, response.RefreshToken)
    })

    // Test login with invalid credentials
    t.Run("InvalidLogin", func(t *testing.T) {
        req := LoginRequest{
            Username: "testuser",
            Password: "wrongpassword",
        }

        _, err := authService.Login(req)
        assert.Error(t, err)
    })

    // Test token validation
    t.Run("TokenValidation", func(t *testing.T) {
        // Login to get token
        req := LoginRequest{
            Username: "testuser",
            Password: "ValidPassword123!",
        }

        response, err := authService.Login(req)
        assert.NoError(t, err)

        // Validate token
        claims, err := jwtService.ValidateAccessToken(response.AccessToken)
        assert.NoError(t, err)
        assert.Equal(t, "testuser", claims.Username)
    })
}

func TestAuthorization(t *testing.T) {
    // Test role-based access control
    t.Run("RoleBasedAccess", func(t *testing.T) {
        // Admin should have all permissions
        assert.True(t, authzService.HasPermission("admin-user", DeviceDelete))

        // Viewer should not have delete permissions
        assert.False(t, authzService.HasPermission("viewer-user", DeviceDelete))
    })

    // Test device-specific access control
    t.Run("DeviceAccess", func(t *testing.T) {
        // User with device access should be able to access device
        assert.True(t, authzService.CanAccessDevice("user1", "device1"))

        // User without device access should not be able to access device
        assert.False(t, authzService.CanAccessDevice("user2", "device1"))
    })
}

func TestPasswordSecurity(t *testing.T) {
    t.Run("PasswordHashing", func(t *testing.T) {
        password := "TestPassword123!"

        // Hash password
        hash, err := passwordService.HashPassword(password)
        assert.NoError(t, err)
        assert.NotEqual(t, password, hash)

        // Verify password
        assert.True(t, passwordService.CheckPassword(password, hash))
        assert.False(t, passwordService.CheckPassword("wrongpassword", hash))
    })

    t.Run("PasswordStrength", func(t *testing.T) {
        // Test strong passwords
        assert.True(t, passwordService.IsStrongPassword("StrongP@ssw0rd"))
        assert.True(t, passwordService.IsStrongPassword("MySecure123!"))

        // Test weak passwords
        assert.False(t, passwordService.IsStrongPassword("weak"))
        assert.False(t, passwordService.IsStrongPassword("password"))
        assert.False(t, passwordService.IsStrongPassword("12345678"))
    })
}

func TestRateLimiting(t *testing.T) {
    t.Run("RateLimiting", func(t *testing.T) {
        // Test rate limiting for login attempts
        for i := 0; i < 10; i++ {
            req := LoginRequest{
                Username: "testuser",
                Password: "wrongpassword",
            }

            _, err := authService.Login(req)
            if i >= 5 { // After 5 attempts, should be rate limited
                assert.Error(t, err)
                assert.Contains(t, err.Error(), "rate limit")
            }
        }
    })
}
```

### 2. Security Checklist

#### Deployment Security Checklist
```yaml
SecurityChecklist:
  Authentication:
    - JWT tokens have appropriate expiration times
    - Password complexity requirements enforced
    - Rate limiting implemented for authentication
    - Session management with proper timeout
    - Multi-factor authentication available

  Authorization:
    - Role-based access control implemented
    - Least privilege principle followed
    - Resource-level access control
    - Permission inheritance and delegation

  DataSecurity:
    - Encryption at rest for sensitive data
    - Encryption in transit (TLS 1.3)
    - Secure password storage (bcrypt)
    - Database connection encryption
    - Backup encryption

  NetworkSecurity:
    - Firewall rules configured
    - VPN access for remote administration
    - Network segmentation
    - Intrusion detection system
    - DDoS protection

  Monitoring:
    - Comprehensive audit logging
    - Real-time security monitoring
    - Intrusion detection alerts
    - Security incident response plan
    - Regular security audits

  Compliance:
    - GDPR compliance for user data
    - Regular vulnerability scanning
    - Penetration testing
    - Security awareness training
    - Incident response procedures
```

This comprehensive security architecture ensures that the device maintenance system is protected against common security threats while maintaining usability and performance.