-- Synthetic v34 benchmark only. IDs repeat across accounts on purpose.
CREATE TEMP TABLE seq(n INTEGER PRIMARY KEY);
INSERT INTO seq WITH RECURSIVE s(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM s WHERE n<40000) SELECT n FROM s;
INSERT INTO users(id,fullname,username,password_hash,created_at,updated_at)
  SELECT n,'Fixture','u'||n,'unused','2026-01-01','2026-01-01' FROM seq WHERE n<=100;
INSERT INTO user_permissions SELECT id,'channels.view','2026-01-01','2026-01-01' FROM users;
INSERT INTO telegram_accounts(id,owner_user_id,server_key,network_type,remote_user_id,status,created_at,updated_at)
  SELECT 'a'||n,1+(n-1)/2,'fixture','telegram',n,'connected','2026-01-01','2026-01-01' FROM seq WHERE n<=200;
INSERT INTO managed_channels(id,account_id,channel_id,client_key,peer_type,title,membership_status,created_at,updated_at,last_synced_at)
  SELECT n,'a'||(1+(n-1)/20),1+(n-1)%20,'fixture','channel','Channel '||n,'member','2026-01-01','2026-01-01','2026-01-01' FROM seq WHERE n<=4000;
INSERT INTO categories(id,name,owner_user_id,name_scope_user_id,created_at,updated_at)
  SELECT n,'folder '||n,1+(n-1)/4,1+(n-1)/4,'2026-01-01','2026-01-01' FROM seq WHERE n<=400;
INSERT INTO channel_categories SELECT m.client_key,CAST(m.channel_id AS TEXT),c.id,'2026-01-01',m.account_id
  FROM managed_channels m JOIN telegram_accounts a ON a.id=m.account_id JOIN categories c ON c.owner_user_id=a.owner_user_id;
INSERT INTO user_channels_permission(user_id,channel_id,permission,effect,created_at,updated_at)
  SELECT a.owner_user_id,m.id,'view','allow','2026-01-01','2026-01-01' FROM managed_channels m JOIN telegram_accounts a ON a.id=m.account_id;
INSERT INTO workflows(id,managed_channel_id,account_id,owner_user_id,created_by,enabled,created_at,updated_at)
  SELECT m.id,m.id,m.account_id,a.owner_user_id,a.owner_user_id,1,'2026-01-01','2026-01-01' FROM managed_channels m JOIN telegram_accounts a ON a.id=m.account_id WHERE m.channel_id=1;
INSERT INTO workflow_destinations(workflow_id,destination_type,client_key,channel_id,position,created_at,updated_at,account_id)
  SELECT w.id,'telegram','fixture',seq.n,seq.n,'2026-01-01','2026-01-01',w.account_id FROM workflows w JOIN seq ON seq.n BETWEEN 2 AND 5;
INSERT INTO webhooks(id,name,url,method,auth_mode,created_by,account_id,owner_user_id,created_at,updated_at)
  SELECT id,'hook','https://example.invalid','POST','none',created_by,account_id,owner_user_id,'2026-01-01','2026-01-01' FROM workflows;
INSERT INTO webhook_sources SELECT id,id,'2026-01-01',account_id FROM workflows;
INSERT INTO automation_events(id,type,network_key,source_client_key,account_id,source_account_id,owner_user_id,managed_channel_id,telegram_channel_id,message_id,occurred_at,received_at,created_at)
  SELECT 'e'||n,'message','fixture','fixture',w.account_id,w.account_id,w.owner_user_id,w.id,1,n,'2026-01-01','2026-01-01','2026-01-01'
  FROM seq JOIN workflows w ON w.id=1+20*((n-1)%200);
INSERT INTO workflow_runs(workflow_id,event_id,status,source_message_id,ai_status,created_at)
  SELECT managed_channel_id,id,'published',message_id,'not_used',created_at FROM automation_events;
INSERT INTO webhook_deliveries(webhook_id,event_id,status,created_at,updated_at)
  SELECT managed_channel_id,id,'succeeded',created_at,created_at FROM automation_events;
INSERT INTO automation_jobs(event_id,job_type,target_id,status,max_attempts,available_at,created_at,updated_at,account_id,owner_user_id)
  SELECT id,'workflow_run',managed_channel_id,CASE WHEN message_id>39800 THEN 'pending' ELSE 'succeeded' END,3,
  created_at,created_at,created_at,account_id,owner_user_id FROM automation_events ORDER BY message_id;
UPDATE automation_jobs SET status='processing',locked_by='fixture',locked_until='2026-01-02' WHERE id>39800 AND id%5=0;
UPDATE automation_jobs SET status='retry_wait' WHERE id>39800 AND id%5=2;
UPDATE automation_jobs SET paused=1 WHERE id>39800 AND id%7=0;
INSERT INTO publish_operations(user_id,account_id,idempotency_key,request_hash,destination_type,destination_id,status,created_at,updated_at)
  SELECT owner_user_id,account_id,id,'body','telegram','fixture','succeeded',created_at,created_at FROM automation_events;
INSERT INTO connection_telemetry_samples(account_id,sampled_at,state,latency_ms)
  SELECT account_id,strftime('%Y-%m-%dT%H:%M:%SZ','2026-01-01','+'||message_id||' seconds'),'connected',10 FROM automation_events;
DROP TABLE seq;
