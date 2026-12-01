-- Aggregate diagnostics; use only on a consistent v34 copy. Checks overlap.
WITH mapping AS (
  SELECT cc.*, c.id AS category_exists, c.owner_user_id AS category_owner,
         a.id AS account_exists, a.owner_user_id AS account_owner,
         a.status, a.deleted_at, a.server_key,
         m.id AS local_id, m.client_key AS registration_server
  FROM channel_categories cc
  LEFT JOIN categories c ON c.id = cc.category_id
  LEFT JOIN telegram_accounts a ON a.id = cc.account_id
  LEFT JOIN managed_channels m ON m.account_id = cc.account_id
    AND m.channel_id = CAST(cc.channel_id AS INTEGER)
    AND CAST(m.channel_id AS TEXT) = cc.channel_id
)
SELECT 'assignments' AS diagnostic, count(*) AS rows FROM channel_categories
UNION ALL SELECT 'exact matches', count(*) FROM mapping WHERE local_id IS NOT NULL
UNION ALL SELECT 'without registration (includes discovery)', count(*) FROM mapping WHERE local_id IS NULL
UNION ALL SELECT 'noncanonical positive int64', count(*) FROM channel_categories
  WHERE typeof(channel_id) <> 'text' OR CAST(channel_id AS INTEGER) <= 0
     OR CAST(CAST(channel_id AS INTEGER) AS TEXT) <> channel_id
UNION ALL SELECT 'missing category/account', count(*) FROM mapping WHERE category_exists IS NULL OR account_exists IS NULL
UNION ALL SELECT 'account quarantined or missing owner', count(*) FROM mapping WHERE status = 'quarantined' OR account_owner IS NULL
UNION ALL SELECT 'account deleted', count(*) FROM mapping WHERE deleted_at IS NOT NULL
UNION ALL SELECT 'category/account owner differs', count(*) FROM mapping WHERE category_owner IS NOT account_owner
UNION ALL SELECT 'assignment route differs from account', count(*) FROM mapping WHERE client_key IS NOT server_key
UNION ALL SELECT 'registration route differs from account', count(*) FROM mapping WHERE local_id IS NOT NULL AND registration_server IS NOT server_key
UNION ALL SELECT 'duplicate account/remote identity groups', count(*) FROM (
  SELECT 1 FROM managed_channels GROUP BY account_id, channel_id HAVING count(*) > 1)
UNION ALL SELECT 'duplicate mapped local/category groups', count(*) FROM (
  SELECT 1 FROM mapping WHERE local_id IS NOT NULL GROUP BY local_id, category_id HAVING count(*) > 1);

-- Private remediation list. The rowid is a locator in this exact backup only.
-- Do not coerce arbitrary text to an ID, or equate every missing row with an orphan.
WITH assessment AS (
  SELECT cc.rowid AS assignment_rowid, cc.category_id,
    (SELECT count(*) FROM managed_channels m WHERE m.account_id=cc.account_id
      AND m.channel_id=CAST(cc.channel_id AS INTEGER)
      AND CAST(m.channel_id AS TEXT)=cc.channel_id) AS exact_registrations,
    CAST(cc.channel_id AS INTEGER)<=0 OR CAST(CAST(cc.channel_id AS INTEGER) AS TEXT)<>cc.channel_id AS invalid_decimal,
    c.id IS NULL OR a.id IS NULL AS missing_parent,
    c.owner_user_id IS NOT a.owner_user_id AS different_owner,
    a.status='quarantined' OR a.owner_user_id IS NULL AS quarantine_or_unowned,
    a.deleted_at IS NOT NULL AS deleted_account,
    cc.client_key IS NOT a.server_key OR EXISTS (
      SELECT 1 FROM managed_channels m WHERE m.account_id=cc.account_id
        AND m.channel_id=CAST(cc.channel_id AS INTEGER)
        AND CAST(m.channel_id AS TEXT)=cc.channel_id AND m.client_key IS NOT a.server_key
    ) AS route_mismatch
  FROM channel_categories cc
  LEFT JOIN telegram_accounts a ON a.id=cc.account_id
  LEFT JOIN categories c ON c.id=cc.category_id
)
SELECT * FROM assessment
WHERE exact_registrations<>1 OR invalid_decimal OR missing_parent OR different_owner
  OR quarantine_or_unowned OR deleted_account OR route_mismatch
ORDER BY assignment_rowid;
