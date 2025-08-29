# GridGuard API - PostgreSQL Migration

## Environment Variables

Create a `.env` file in your project root:

```env
# Database Configuration
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=gridguard
DB_PORT=5432
DB_SSL_MODE=disable
DB_TIMEZONE=UTC
DB_DEBUG=true

# Other existing environment variables...
FIREBASE_PROJECT_ID=your_project_id
# etc...
```

## Setup Steps

1. **Install PostgreSQL dependencies:**
```bash
go get gorm.io/gorm
go get gorm.io/driver/postgres
go get github.com/google/uuid
```

2. **Create database:**
```sql
CREATE DATABASE gridguard;
```

3. **Run schema (optional - GORM will auto-migrate):**
```bash
psql -U postgres -d gridguard -f database/schema.sql
```

4. **Update your main.go:**
```go
import (
    "gridguard-api/database"
    // ... other imports
)

func main() {
    // Connect to database
    database.ConnectDatabase()
    
    // Run migrations
    database.AutoMigrate()
    
    // ... rest of your app setup
}
```

## Key Changes from Firestore:

### ✅ Benefits:
- **Better Performance**: Indexes, joins, complex queries
- **ACID Transactions**: Data consistency guaranteed
- **Rich Queries**: SQL aggregations, analytics
- **Relationships**: Foreign keys, cascading deletes
- **Backup/Recovery**: Standard PostgreSQL tools

### 🔄 Code Changes Needed:

1. **Replace Firestore service layer with GORM queries**
2. **Update controller logic for relational data**
3. **Use transactions for complex operations**
4. **Leverage SQL joins instead of multiple queries**

### Example Query Comparison:

**Old Firestore:**
```go
// Multiple queries needed
devices := getUserDevices(userID)
for _, device := range devices {
    stats := getDeviceStats(device.ID)
    events := getRecentEvents(device.ID)
}
```

**New PostgreSQL:**
```go
// Single query with joins
var devices []models.Device
database.DB.Preload("Stats").Preload("PowerEvents").
    Joins("JOIN device_users ON devices.device_id = device_users.device_id").
    Where("device_users.user_id = ?", userID).
    Find(&devices)
```

## Migration Strategy:

1. **Phase 1**: Setup PostgreSQL alongside Firestore
2. **Phase 2**: Migrate services one by one
3. **Phase 3**: Data migration from Firestore to PostgreSQL
4. **Phase 4**: Remove Firestore dependencies

Would you like me to start updating your service layer for PostgreSQL?
