# Target model and boundaries

|Resource or boundary|Target reference|Reason / acceptance gate|
|---|---|---|
|Browser → managed registration|Existing local ID in local-resource routes|Resolve once with account/owner scope. Never equate registered with visible. Preserve remote-ID-as-string response fields.|
|Bound worker → registry|`(account_id, channel_id)` → local ID + owner|Existing unique key, one indexed lookup and at most one join. Verify the worker's route at the trust boundary before removing any route check.|
|Category → registered membership|`(managed_channel_id, category_id)`; reverse `(category_id, managed_channel_id)`|Suitable for *registered* resources. An all-FK bridge alone is **insufficient** for current discovery semantics.|
|Category → discovery selection|Keep current representation until lifecycle decided|Options: retain a single account/remote selection bridge, or keep pending selections separately, promote atomically on registration, define unregister/re-register behavior. Never create a managed row just to satisfy a FK.|
|Publish reservation|`(user_id, COALESCE(account_id,''), key)` → exactly one durable operation|Existing unique key. Commit a short write-first reservation; do external work only for the winner.|
|Webhook subscriptions / workflow targets|Keep local source FKs; preserve multiple destinations/subscriptions and destination account|Batch children for a page; same-account checks at dispatch remain necessary.|
|Automation, operations and history|Keep distinct event, job, delivery, attempt, run and publication identities|External effects, leases, revisions and retry cardinalities differ. Do not replace with nested JSON.|
|Authorization|Live global grants + resource ownership and existing visibility checks|No new generic ACL or derived read model. Persisted permission semantics and owner scope must not be changed as an optimization.|

For a staged managed-membership split, exact registered rows map one-to-one to a local FK; unresolved selections need an explicit transition and retention policy. Keep the original table readable and authoritative until row-by-row equality, FK checks, atomic promotion, cascade behavior and rollback are tested. No target diagram should imply that the unresolved policy has already been adopted.
