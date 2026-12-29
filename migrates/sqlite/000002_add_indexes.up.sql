-- Add indexes for frequently queried columns to improve performance

-- Pipeline version indexes (used in max queries and lookups)
CREATE INDEX IF NOT EXISTS idx_pipeline_version_pipeline_id ON t_pipeline_version (pipeline_id);
CREATE INDEX IF NOT EXISTS idx_pipeline_version_number ON t_pipeline_version (pipeline_id, number);

-- Build indexes (used in status queries and dashboard)
CREATE INDEX IF NOT EXISTS idx_build_pipeline_id ON t_build (pipeline_id);
CREATE INDEX IF NOT EXISTS idx_build_status ON t_build (status);
CREATE INDEX IF NOT EXISTS idx_build_created ON t_build (created);

-- Organization and permission indexes
CREATE INDEX IF NOT EXISTS idx_org_pipe_org_id ON t_org_pipe (org_id);
CREATE INDEX IF NOT EXISTS idx_org_pipe_pipe_id ON t_org_pipe (pipe_id);
CREATE INDEX IF NOT EXISTS idx_user_org_org_id ON t_user_org (org_id);

-- Artifact indexes for repository lookups
CREATE INDEX IF NOT EXISTS idx_artifact_package_repo_id ON t_artifact_package (repo_id);
CREATE INDEX IF NOT EXISTS idx_artifact_version_package_id ON t_artifact_version (package_id);
