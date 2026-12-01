# Index and FK evidence

KEEP = enforces uniqueness or was used by the recorded workload. VERIFY = retained pending workload evidence. Prefix matches compare key order, collation and direction and exclude partial/expression indexes; they are review candidates, not proof of redundancy.

|Table|Index|Key|Disposition|Evidence / longer index sharing prefix|
|---|---|---|---|---|
|automation_channel_pts|automation_channel_pts_account_idx|account_id|KEEP|Q-254 (EQP)|
|automation_channel_pts|sqlite_autoindex_automation_channel_pts_1|client_key, user_id, channel_id|KEEP|UNIQUE/PK, Q-038 (EQP), Q-040 (EQP)|
|automation_checkpoints|sqlite_autoindex_automation_checkpoints_1|client_key, channel_id|KEEP|UNIQUE/PK, Q-043 (EQP)|
|automation_event_sources|automation_event_sources_account_idx|account_id|KEEP|Q-254 (EQP)|
|automation_event_sources|automation_event_sources_client_idx|client_key|VERIFY|no measured read here|
|automation_event_sources|sqlite_autoindex_automation_event_sources_1|event_id, client_key|KEEP|UNIQUE/PK, Q-011 (EQP)|
|automation_events|automation_events_account_idx|account_id|KEEP|Q-254 (EQP), sqlite_autoindex_automation_events_2|
|automation_events|automation_events_received_idx|received_at|VERIFY|no measured read here|
|automation_events|automation_events_channel_idx|managed_channel_id, message_id|KEEP|Q-012 (EQP), Q-232 (EQP)|
|automation_events|sqlite_autoindex_automation_events_2|account_id, type, network_key, telegram_channel_id, message_id, event_revision|KEEP|UNIQUE/PK, Q-007 (EQP)|
|automation_events|sqlite_autoindex_automation_events_1|id|KEEP|UNIQUE/PK, Q-010 (EQP), Q-273 (EQP)|
|automation_jobs|automation_jobs_account_idx|account_id|KEEP|Q-017, Q-027 (EQP), Q-028 (EQP), Q-249 (EQP), Q-254 (EQP)|
|automation_jobs|automation_jobs_target_idx|job_type, target_id, id|KEEP|Q-018 (EQP)|
|automation_jobs|automation_jobs_lease_idx|status, locked_until|KEEP|Q-017, Q-032 (EQP), Q-033 (EQP)|
|automation_jobs|automation_jobs_claim_idx|status, available_at|KEEP|Q-017|
|automation_jobs|sqlite_autoindex_automation_jobs_1|job_type, target_id, event_id|KEEP|UNIQUE/PK, Q-014 (EQP)|
|automation_outbound_messages|automation_outbound_messages_lookup_idx|client_key, channel_id, remote_message_id|VERIFY|no measured read here|
|automation_outbound_messages|sqlite_autoindex_automation_outbound_messages_1|network_key, client_key, channel_id, remote_message_id|KEEP|UNIQUE/PK, Q-045 (EQP)|
|automation_peer_hashes|automation_peer_hashes_account_idx|account_id|KEEP|Q-254 (EQP)|
|automation_peer_hashes|sqlite_autoindex_automation_peer_hashes_1|client_key, user_id, peer_kind, peer_id|KEEP|UNIQUE/PK, Q-041 (EQP)|
|automation_update_states|automation_update_states_account_idx|account_id|KEEP|Q-254 (EQP)|
|automation_update_states|sqlite_autoindex_automation_update_states_1|client_key, user_id|KEEP|UNIQUE/PK, Q-034 (EQP), Q-036 (EQP)|
|categories|categories_owner_name_idx|name_scope_user_id, name|KEEP|UNIQUE/PK|
|categories|categories_owner_idx|owner_user_id|KEEP|Q-262 (EQP)|
|channel_categories|channel_categories_account_idx|account_id, channel_id|KEEP|Q-066 (EQP), Q-254 (EQP), sqlite_autoindex_channel_categories_1|
|channel_categories|sqlite_autoindex_channel_categories_1|account_id, channel_id, category_id|KEEP|UNIQUE/PK, Q-073, Q-063 (EQP), Q-071 (EQP), Q-077 (EQP), Q-078 (EQP)|
|channel_copy_items|channel_copy_items_progress_idx|operation_id, status, source_message_id|KEEP|Q-086 (EQP), Q-097 (EQP)|
|channel_copy_items|sqlite_autoindex_channel_copy_items_1|operation_id, source_message_id|KEEP|UNIQUE/PK, Q-090 (EQP), Q-092 (EQP), Q-093 (EQP), Q-096 (EQP), Q-097 (EQP)|
|channel_copy_operations|channel_copy_operations_owner_idx|user_id, public_id|KEEP|Q-262 (EQP)|
|channel_copy_operations|channel_copy_operations_idempotency_idx|user_id, source_account_id, idempotency_key (partial)|KEEP|UNIQUE/PK|
|channel_copy_operations|sqlite_autoindex_channel_copy_operations_1|public_id|KEEP|UNIQUE/PK|
|channel_creation_operations|channel_creation_operations_account_idx|account_id|KEEP|Q-254 (EQP)|
|channel_creation_operations|channel_creation_operations_created_idx|created_at|VERIFY|no measured read here|
|channel_creation_operations|sqlite_autoindex_channel_creation_operations_1|user_id, client_key, idempotency_key|KEEP|UNIQUE/PK, Q-108 (EQP), Q-112 (EQP)|
|connection_telemetry_samples|connection_telemetry_sampled_at_idx|sampled_at|KEEP|Q-115 (EQP)|
|connection_telemetry_samples|connection_telemetry_account_time_idx|account_id, sampled_at|KEEP|UNIQUE/PK, Q-003 (EQP), Q-114 (EQP)|
|hardware_resource_samples|hardware_resource_sampled_at_idx|sampled_at|KEEP|Q-117 (EQP), Q-118 (EQP), Q-120 (EQP), sqlite_autoindex_hardware_resource_samples_1|
|hardware_resource_samples|sqlite_autoindex_hardware_resource_samples_1|sampled_at|KEEP|UNIQUE/PK, hardware_resource_sampled_at_idx|
|legacy_session_adoptions|legacy_session_adoptions_key_idx|legacy_key|VERIFY|sqlite_autoindex_legacy_session_adoptions_1|
|legacy_session_adoptions|sqlite_autoindex_legacy_session_adoptions_1|legacy_key, account_id, adopted_by, adopted_at|KEEP|UNIQUE/PK, Q-251 (EQP), Q-254 (EQP), Q-262 (EQP)|
|login_attempts|login_attempts_expires_idx|expires_at|VERIFY|no measured read here|
|login_attempts|login_attempts_account_idx|account_id|KEEP|Q-254 (EQP)|
|login_attempts|login_attempts_owner_idx|owner_user_id, created_at|KEEP|Q-126 (EQP), Q-262 (EQP)|
|login_attempts|sqlite_autoindex_login_attempts_1|id|KEEP|UNIQUE/PK, Q-122 (EQP), Q-123 (EQP), Q-124 (EQP)|
|managed_channels|managed_channels_account_idx|account_id|KEEP|Q-073, Q-185 (EQP), Q-231 (EQP), Q-254 (EQP), sqlite_autoindex_managed_channels_1|
|managed_channels|managed_channels_client_channel_idx|client_key, channel_id|KEEP|Q-213 (EQP), Q-219 (EQP), Q-220 (EQP), Q-340 (EQP)|
|managed_channels|sqlite_autoindex_managed_channels_1|account_id, channel_id|KEEP|UNIQUE/PK, Q-213, Q-082 (EQP), Q-179 (EQP), Q-180 (EQP), Q-181 (EQP), Q-183 (EQP), Q-186 (EQP), Q-227 (EQP), Q-228 (EQP)|
|message_edit_operations|message_edit_operations_account_idx|account_id|KEEP|Q-254 (EQP)|
|message_edit_operations|message_edit_operations_media_idx|media_staging_name (partial)|VERIFY|no measured read here|
|message_edit_operations|message_edit_operations_created_idx|created_at|VERIFY|no measured read here|
|message_edit_operations|message_edit_operations_target_idx|client_key, destination_channel_id, target_message_id, created_at|VERIFY|no measured read here|
|message_edit_operations|message_edit_operations_owner_idx|user_id, created_at|KEEP|Q-262 (EQP)|
|message_edit_operations|message_edit_operations_status_idx|status, updated_at|KEEP|Q-145 (EQP), Q-146 (EQP)|
|message_edit_operations|message_edit_operations_idem_idx|user_id, idempotency_key (partial)|KEEP|UNIQUE/PK|
|message_edit_operations|sqlite_autoindex_message_edit_operations_1|public_id|KEEP|UNIQUE/PK|
|message_send_operations|message_send_operations_idem_idx|user_id, (expression; see catalog), idempotency_key (partial)|KEEP|UNIQUE/PK|
|message_send_operations|message_send_operations_account_idx|account_id|KEEP|Q-001 (EQP), Q-002 (EQP), Q-254 (EQP)|
|message_send_operations|message_send_operations_media_idx|media_staging_name (partial)|KEEP|Q-197 (EQP)|
|message_send_operations|message_send_operations_created_idx|created_at|VERIFY|no measured read here|
|message_send_operations|message_send_operations_owner_idx|user_id, created_at|KEEP|Q-193 (EQP)|
|message_send_operations|message_send_operations_status_idx|status, updated_at|KEEP|Q-198 (EQP)|
|message_send_operations|sqlite_autoindex_message_send_operations_1|public_id|KEEP|UNIQUE/PK, Q-192 (EQP)|
|publish_operations|publish_operations_user_account_key_idx|user_id, (expression; see catalog), idempotency_key|KEEP|UNIQUE/PK, Q-174, Q-262 (EQP)|
|publish_operations|publish_operations_account_idx|account_id|KEEP|Q-174, Q-254 (EQP)|
|publish_operations|publish_operations_user_idx|user_id, created_at|KEEP|Q-318 (EQP)|
|telegram_accounts|telegram_accounts_status_idx|status|VERIFY|no measured read here|
|telegram_accounts|telegram_accounts_owner_idx|owner_user_id|KEEP|Q-073, Q-189 (EQP), Q-238 (EQP), Q-240 (EQP), Q-262 (EQP)|
|telegram_accounts|telegram_accounts_owner_remote_idx|owner_user_id, server_key, remote_user_id (partial)|KEEP|UNIQUE/PK|
|telegram_accounts|sqlite_autoindex_telegram_accounts_1|id|KEEP|UNIQUE/PK, Q-017, Q-213, Q-010 (EQP), Q-018 (EQP), Q-061 (EQP), Q-062 (EQP), Q-064 (EQP), Q-066 (EQP), Q-076 (EQP), Q-082 (EQP), Q-175 (EQP), Q-190 (EQP), Q-216 (EQP), Q-233 (EQP), Q-234 (EQP), Q-236 (EQP), Q-237 (EQP), Q-239 (EQP), Q-242 (EQP), Q-243 (EQP), Q-244 (EQP), Q-245 (EQP), Q-248 (EQP), Q-252 (EQP), Q-253 (EQP), Q-254 (EQP), Q-273 (EQP), Q-285 (EQP), Q-293 (EQP), Q-335 (EQP), Q-340 (EQP), Q-341 (EQP)|
|user_categories_permission|user_categories_permission_category_idx|category_id|VERIFY|no measured read here|
|user_categories_permission|sqlite_autoindex_user_categories_permission_1|user_id, category_id, permission|KEEP|UNIQUE/PK, Q-262 (EQP)|
|user_channels_permission|user_channels_permission_channel_idx|channel_id|KEEP|Q-232 (EQP)|
|user_channels_permission|sqlite_autoindex_user_channels_permission_1|user_id, channel_id, permission|KEEP|UNIQUE/PK, Q-262 (EQP)|
|user_permissions|sqlite_autoindex_user_permissions_1|user_id, permission|KEEP|UNIQUE/PK, Q-159, Q-163 (EQP), Q-262 (EQP), Q-264 (EQP), Q-265 (EQP), Q-269 (EQP)|
|user_wordpress_permission|user_wordpress_permission_site_idx|site_id|KEEP|Q-313 (EQP)|
|user_wordpress_permission|sqlite_autoindex_user_wordpress_permission_1|user_id, site_id, permission|KEEP|UNIQUE/PK, Q-262 (EQP)|
|users|sqlite_autoindex_users_1|username|KEEP|UNIQUE/PK, Q-266 (EQP)|
|webhook_attempts|webhook_attempts_delivery_idx|delivery_id, attempt_number|KEEP|Q-280 (EQP), Q-281 (EQP), sqlite_autoindex_webhook_attempts_1|
|webhook_attempts|sqlite_autoindex_webhook_attempts_1|delivery_id, attempt_number|KEEP|UNIQUE/PK, webhook_attempts_delivery_idx|
|webhook_deliveries|webhook_deliveries_status_idx|status, next_attempt_at|VERIFY|no measured read here|
|webhook_deliveries|webhook_deliveries_list_idx|webhook_id, created_at|KEEP|Q-298 (EQP)|
|webhook_deliveries|sqlite_autoindex_webhook_deliveries_1|webhook_id, event_id|KEEP|UNIQUE/PK, Q-274 (EQP)|
|webhook_sources|webhook_sources_account_idx|account_id|KEEP|Q-254 (EQP)|
|webhook_sources|webhook_sources_channel_idx|managed_channel_id|KEEP|Q-232 (EQP)|
|webhook_sources|sqlite_autoindex_webhook_sources_1|webhook_id, managed_channel_id|KEEP|UNIQUE/PK, Q-301, Q-302, Q-298 (EQP), Q-303 (EQP)|
|webhooks|webhooks_account_idx|account_id|KEEP|Q-301, Q-254 (EQP)|
|wordpress_monitoring_samples|wordpress_monitoring_time_idx|sampled_at|KEEP|Q-317 (EQP)|
|wordpress_monitoring_samples|wordpress_monitoring_site_time_idx|site_id, sampled_at|KEEP|Q-313 (EQP), Q-316 (EQP)|
|wordpress_site_categories|wordpress_site_categories_category_idx|category_id|KEEP|Q-211 (EQP)|
|wordpress_site_categories|sqlite_autoindex_wordpress_site_categories_1|site_id, category_id|KEEP|UNIQUE/PK, Q-206 (EQP), Q-207 (EQP), Q-210 (EQP), Q-313 (EQP)|
|wordpress_sites|wordpress_sites_owner_idx|owner_user_id|KEEP|Q-262 (EQP)|
|wordpress_sites|sqlite_autoindex_wordpress_sites_1|url|KEEP|UNIQUE/PK|
|workflow_destinations|workflow_destinations_workflow_idx|workflow_id, position|KEEP|Q-334, Q-342 (EQP), Q-355 (EQP)|
|workflow_publications|workflow_publications_account_idx|account_id|KEEP|Q-254 (EQP)|
|workflow_publications|workflow_publications_remote_idx|destination_type, client_key, channel_id, remote_message_id|KEEP|Q-331 (EQP)|
|workflow_publications|workflow_publications_destination_idx|workflow_run_id, destination_type, (expression; see catalog), client_key, channel_id, site_id|KEEP|UNIQUE/PK, Q-319 (EQP), Q-333 (EQP)|
|workflow_runs|workflow_runs_status_idx|status, created_at|VERIFY|no measured read here|
|workflow_runs|workflow_runs_list_idx|workflow_id, created_at|KEEP|Q-355 (EQP)|
|workflow_runs|sqlite_autoindex_workflow_runs_1|workflow_id, event_id|KEEP|UNIQUE/PK, Q-320 (EQP)|
|workflows|workflows_account_idx|account_id|KEEP|Q-254 (EQP)|
|workflows|sqlite_autoindex_workflows_1|managed_channel_id|KEEP|UNIQUE/PK, Q-232 (EQP), Q-349 (EQP), Q-350 (EQP)|

## Child-key probes

Unconditional leading-key support for parent deletes; a partial index may still serve a narrower application predicate.

|Child|Parent|FK columns|Leading index|
|---|---|---|---|
|automation_channel_pts|telegram_accounts|account_id|automation_channel_pts_account_idx|
|automation_event_sources|telegram_accounts|account_id|automation_event_sources_account_idx|
|automation_event_sources|automation_events|event_id|sqlite_autoindex_automation_event_sources_1|
|automation_events|managed_channels|managed_channel_id|automation_events_channel_idx|
|automation_events|telegram_accounts|account_id|automation_events_account_idx, sqlite_autoindex_automation_events_2|
|automation_jobs|telegram_accounts|account_id|automation_jobs_account_idx|
|automation_peer_hashes|telegram_accounts|account_id|automation_peer_hashes_account_idx|
|automation_update_states|telegram_accounts|account_id|automation_update_states_account_idx|
|categories|users|owner_user_id|categories_owner_idx|
|channel_categories|telegram_accounts|account_id|channel_categories_account_idx, sqlite_autoindex_channel_categories_1|
|channel_categories|categories|category_id|no unconditional leading index|
|channel_copy_items|channel_copy_operations|operation_id|channel_copy_items_progress_idx, sqlite_autoindex_channel_copy_items_1|
|channel_copy_operations|managed_channels|destination_local_channel_id|no unconditional leading index|
|channel_copy_operations|telegram_accounts|destination_account_id|no unconditional leading index|
|channel_copy_operations|managed_channels|source_local_channel_id|no unconditional leading index|
|channel_copy_operations|telegram_accounts|source_account_id|no unconditional leading index|
|channel_copy_operations|users|user_id|channel_copy_operations_owner_idx|
|channel_creation_operations|telegram_accounts|account_id|channel_creation_operations_account_idx|
|legacy_session_adoptions|users|adopted_by|no unconditional leading index|
|legacy_session_adoptions|telegram_accounts|account_id|no unconditional leading index|
|login_attempts|telegram_accounts|account_id|login_attempts_account_idx|
|login_attempts|users|owner_user_id|login_attempts_owner_idx|
|managed_channels|telegram_accounts|account_id|managed_channels_account_idx, sqlite_autoindex_managed_channels_1|
|message_edit_operations|telegram_accounts|account_id|message_edit_operations_account_idx|
|message_edit_operations|users|user_id|message_edit_operations_owner_idx|
|message_send_operations|telegram_accounts|account_id|message_send_operations_account_idx|
|publish_operations|telegram_accounts|account_id|publish_operations_account_idx|
|publish_operations|users|user_id|publish_operations_user_account_key_idx, publish_operations_user_idx|
|telegram_accounts|users|owner_user_id|telegram_accounts_owner_idx|
|user_categories_permission|categories|category_id|user_categories_permission_category_idx|
|user_categories_permission|users|user_id|sqlite_autoindex_user_categories_permission_1|
|user_channels_permission|managed_channels|channel_id|user_channels_permission_channel_idx|
|user_channels_permission|users|user_id|sqlite_autoindex_user_channels_permission_1|
|user_permissions|users|user_id|sqlite_autoindex_user_permissions_1|
|user_wordpress_permission|wordpress_sites|site_id|user_wordpress_permission_site_idx|
|user_wordpress_permission|users|user_id|sqlite_autoindex_user_wordpress_permission_1|
|webhook_attempts|webhook_deliveries|delivery_id|webhook_attempts_delivery_idx, sqlite_autoindex_webhook_attempts_1|
|webhook_deliveries|automation_events|event_id|no unconditional leading index|
|webhook_deliveries|webhooks|webhook_id|webhook_deliveries_list_idx, sqlite_autoindex_webhook_deliveries_1|
|webhook_sources|telegram_accounts|account_id|webhook_sources_account_idx|
|webhook_sources|managed_channels|managed_channel_id|webhook_sources_channel_idx|
|webhook_sources|webhooks|webhook_id|sqlite_autoindex_webhook_sources_1|
|webhooks|telegram_accounts|account_id|webhooks_account_idx|
|webhooks|users|created_by|no unconditional leading index|
|wordpress_monitoring_samples|wordpress_sites|site_id|wordpress_monitoring_site_time_idx|
|wordpress_site_categories|categories|category_id|wordpress_site_categories_category_idx|
|wordpress_site_categories|wordpress_sites|site_id|sqlite_autoindex_wordpress_site_categories_1|
|wordpress_sites|users|owner_user_id|wordpress_sites_owner_idx|
|workflow_destinations|telegram_accounts|account_id|no unconditional leading index|
|workflow_destinations|workflows|workflow_id|workflow_destinations_workflow_idx|
|workflow_publications|telegram_accounts|account_id|workflow_publications_account_idx|
|workflow_publications|workflow_runs|workflow_run_id|workflow_publications_destination_idx|
|workflow_runs|automation_events|event_id|no unconditional leading index|
|workflow_runs|workflows|workflow_id|workflow_runs_list_idx, sqlite_autoindex_workflow_runs_1|
|workflows|telegram_accounts|account_id|workflows_account_idx|
|workflows|users|created_by|no unconditional leading index|
|workflows|managed_channels|managed_channel_id|sqlite_autoindex_workflows_1|
