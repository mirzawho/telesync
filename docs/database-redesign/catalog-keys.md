# Catalog keys and foreign-key graph

|Table|Declared primary key|Other uniqueness (partial predicates in catalog)|Child column → parent (delete action)|
|---|---|---|---|
|automation_channel_pts|client_key, user_id, channel_id|—|account_id → telegram_accounts.id (CASCADE)|
|automation_checkpoints|client_key, channel_id|—|—|
|automation_event_sources|event_id, client_key|—|account_id → telegram_accounts.id (CASCADE); event_id → automation_events.id (CASCADE)|
|automation_events|id|account_id, type, network_key, telegram_channel_id, message_id, event_revision|managed_channel_id → managed_channels.id (CASCADE); account_id → telegram_accounts.id (CASCADE)|
|automation_jobs|id|job_type, target_id, event_id|account_id → telegram_accounts.id (CASCADE)|
|automation_outbound_messages|id|network_key, client_key, channel_id, remote_message_id|—|
|automation_peer_hashes|client_key, user_id, peer_kind, peer_id|—|account_id → telegram_accounts.id (CASCADE)|
|automation_update_states|client_key, user_id|—|account_id → telegram_accounts.id (CASCADE)|
|categories|id|name_scope_user_id, name|owner_user_id → users.id (SET NULL)|
|channel_categories|account_id, channel_id, category_id|—|account_id → telegram_accounts.id (CASCADE); category_id → categories.id (CASCADE)|
|channel_copy_items|id|operation_id, source_message_id|operation_id → channel_copy_operations.id (CASCADE)|
|channel_copy_operations|id|user_id, source_account_id, idempotency_key; public_id|destination_local_channel_id → managed_channels.id (CASCADE); destination_account_id → telegram_accounts.id (CASCADE); source_local_channel_id → managed_channels.id (CASCADE); source_account_id → telegram_accounts.id (CASCADE); user_id → users.id (CASCADE)|
|channel_creation_operations|id|user_id, client_key, idempotency_key|account_id → telegram_accounts.id (CASCADE)|
|connection_telemetry_samples|id|account_id, sampled_at|—|
|hardware_resource_samples|id|sampled_at|—|
|legacy_session_adoptions|id|legacy_key, account_id, adopted_by, adopted_at|adopted_by → users.id (NO ACTION); account_id → telegram_accounts.id (NO ACTION)|
|login_attempts|id|—|account_id → telegram_accounts.id (CASCADE); owner_user_id → users.id (CASCADE)|
|managed_channels|id|account_id, channel_id|account_id → telegram_accounts.id (CASCADE)|
|message_edit_operations|id|user_id, idempotency_key; public_id|account_id → telegram_accounts.id (CASCADE); user_id → users.id (CASCADE)|
|message_send_operations|id|user_id, (expression; see catalog), idempotency_key; public_id|account_id → telegram_accounts.id (CASCADE)|
|publish_operations|id|user_id, (expression; see catalog), idempotency_key|account_id → telegram_accounts.id (CASCADE); user_id → users.id (CASCADE)|
|schema_version|none|—|—|
|sqlite_sequence|none|—|—|
|telegram_accounts|id|owner_user_id, server_key, remote_user_id|owner_user_id → users.id (CASCADE)|
|user_categories_permission|id|user_id, category_id, permission|category_id → categories.id (CASCADE); user_id → users.id (CASCADE)|
|user_channels_permission|id|user_id, channel_id, permission|channel_id → managed_channels.id (CASCADE); user_id → users.id (CASCADE)|
|user_permissions|user_id, permission|—|user_id → users.id (CASCADE)|
|user_wordpress_permission|id|user_id, site_id, permission|site_id → wordpress_sites.id (CASCADE); user_id → users.id (CASCADE)|
|users|id|username|—|
|webhook_attempts|id|delivery_id, attempt_number|delivery_id → webhook_deliveries.id (CASCADE)|
|webhook_deliveries|id|webhook_id, event_id|event_id → automation_events.id (CASCADE); webhook_id → webhooks.id (CASCADE)|
|webhook_sources|webhook_id, managed_channel_id|—|account_id → telegram_accounts.id (CASCADE); managed_channel_id → managed_channels.id (CASCADE); webhook_id → webhooks.id (CASCADE)|
|webhooks|id|—|account_id → telegram_accounts.id (CASCADE); created_by → users.id (CASCADE)|
|wordpress_monitoring_samples|id|—|site_id → wordpress_sites.id (CASCADE)|
|wordpress_site_categories|site_id, category_id|—|category_id → categories.id (CASCADE); site_id → wordpress_sites.id (CASCADE)|
|wordpress_sites|id|url|owner_user_id → users.id (SET NULL)|
|workflow_destinations|id|—|account_id → telegram_accounts.id (NO ACTION); workflow_id → workflows.id (CASCADE)|
|workflow_publications|id|workflow_run_id, destination_type, (expression; see catalog), client_key, channel_id, site_id|account_id → telegram_accounts.id (NO ACTION); workflow_run_id → workflow_runs.id (CASCADE)|
|workflow_runs|id|workflow_id, event_id|event_id → automation_events.id (CASCADE); workflow_id → workflows.id (CASCADE)|
|workflows|id|managed_channel_id|account_id → telegram_accounts.id (CASCADE); created_by → users.id (CASCADE); managed_channel_id → managed_channels.id (CASCADE)|
