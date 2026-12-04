ALTER TABLE account_proxy_quality_configs
    ADD COLUMN IF NOT EXISTS last_binding_change_at timestamptz;
