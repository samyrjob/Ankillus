\getenv backup_db_password BACKUP_DB_PASSWORD
\getenv backup_db_user BACKUP_DB_USER


CREATE ROLE :"backup_db_user"
WITH LOGIN PASSWORD :'backup_db_password';
GRANT SELECT ON ALL TABLES IN SCHEMA PUBLIC TO :"backup_db_user";

GRANT USAGE ON SCHEMA PUBLIC TO :"backup_db_user";

GRANT SELECT  ON ALL SEQUENCES IN SCHEMA PUBLIC TO :"backup_db_user";

SELECT set_config('ankillus.backup_role', :'backup_db_user', false);
DO $$
DECLARE 
    obj RECORD;
BEGIN 
    for obj IN SELECT oid FROM pg_largeobject_metadata
    LOOP
    EXECUTE format(
        'GRANT SELECT ON LARGE OBJECT %s TO %I',
        obj.oid,
        current_setting('ankillus.backup_role')

    );
    END LOOP;
END $$;

