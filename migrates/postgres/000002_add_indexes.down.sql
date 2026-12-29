-- Remove indexes added in migration 000002

DROP INDEX IF EXISTS idx_pipeline_version_pipeline_id;
DROP INDEX IF EXISTS idx_pipeline_version_number;
DROP INDEX IF EXISTS idx_build_pipeline_id;
DROP INDEX IF EXISTS idx_build_status;
DROP INDEX IF EXISTS idx_build_created;
DROP INDEX IF EXISTS idx_org_pipe_org_id;
DROP INDEX IF EXISTS idx_org_pipe_pipe_id;
DROP INDEX IF EXISTS idx_user_org_org_id;
DROP INDEX IF EXISTS idx_artifact_package_repo_id;
DROP INDEX IF EXISTS idx_artifact_version_package_id;
