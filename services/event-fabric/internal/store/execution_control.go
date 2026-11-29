package store

import (
 "context"
 "database/sql"
 "errors"
 "time"
)

var ErrExecutionPaused = errors.New("execution is paused")

type ExecutionControl struct {
 Paused bool `json:"paused"`
 Version int64 `json:"version"`
 UpdatedAt time.Time `json:"updated_at"`
}

func (s Store) ExecutionControl(ctx context.Context)(ExecutionControl,error){
 var c ExecutionControl
 err:=s.DB.QueryRowContext(ctx,"SELECT paused,version,updated_at FROM execution_control WHERE singleton").Scan(&c.Paused,&c.Version,&c.UpdatedAt)
 return c,err
}

// Lock before claiming jobs or queuing new work. A pause acknowledges only
// after all current shared holders have committed or rolled back.
func executionAllowed(ctx context.Context,tx *sql.Tx)(bool,error){
 var paused bool
 err:=tx.QueryRowContext(ctx,"SELECT paused FROM execution_control WHERE singleton FOR SHARE").Scan(&paused)
 return !paused,err
}

// SetExecutionControl is a compare-and-set with a transactional audit record.
// Operators may pause; only approvers may resume. No implicit resume on restart.
func(s Store) SetExecutionControl(ctx context.Context,expected int64,paused bool,role string)(ExecutionControl,error){
 var c ExecutionControl
 if (paused&&role!="operator")||(!paused&&role!="approver"){return c,ErrRole}
 tx,err:=s.DB.BeginTx(ctx,nil)
 if err!=nil{return c,err}
 defer tx.Rollback()
 err=tx.QueryRowContext(ctx,"SELECT paused,version,updated_at FROM execution_control WHERE singleton FOR UPDATE").Scan(&c.Paused,&c.Version,&c.UpdatedAt)
 if err!=nil{return c,err}
 if c.Version!=expected{return c,ErrVersion}
 if c.Paused!=paused{
  err=tx.QueryRowContext(ctx,"UPDATE execution_control SET paused=$1,version=version+1,updated_at=now() WHERE singleton RETURNING paused,version,updated_at",paused).Scan(&c.Paused,&c.Version,&c.UpdatedAt)
  if err!=nil{return c,err}
  if _,err=tx.ExecContext(ctx,"INSERT INTO execution_control_audit(version,paused,actor_role) VALUES($1,$2,$3)",c.Version,c.Paused,role);err!=nil{return c,err}
 }
 return c,tx.Commit()
}

type ExecutionControlAuditEntry struct {
 Version int64 `json:"version"`
 Paused bool `json:"paused"`
 ActorRole string `json:"actor_role"`
 CreatedAt time.Time `json:"created_at"`
}
type ExecutionControlAuditPage struct {
 Entries []ExecutionControlAuditEntry `json:"entries"`
 NextAfter *int64 `json:"next_after,omitempty"`
}
func(s Store) ExecutionControlAudit(ctx context.Context,after int64)(ExecutionControlAuditPage,error){
 page:=ExecutionControlAuditPage{Entries:make([]ExecutionControlAuditEntry,0)}
 rows,err:=s.DB.QueryContext(ctx,"SELECT version,paused,actor_role,created_at FROM execution_control_audit WHERE version>$1 ORDER BY version LIMIT 101",after)
 if err!=nil{return page,err}
 defer rows.Close()
 for rows.Next(){
  var e ExecutionControlAuditEntry
  if err=rows.Scan(&e.Version,&e.Paused,&e.ActorRole,&e.CreatedAt);err!=nil{return page,err}
  if len(page.Entries)==100{v:=page.Entries[99].Version;page.NextAfter=&v;break}
  page.Entries=append(page.Entries,e)
 }
 return page,rows.Err()
}
