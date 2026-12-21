CREATE FUNCTION cleanup_orphan_collections() RETURNS void
LANGUAGE sql AS $$
    UPDATE collections AS c
    SET deleted_at = CURRENT_TIMESTAMP
    WHERE c.deleted_at IS NULL
      AND NOT c.is_admin
      AND NOT c.is_published
      AND NOT EXISTS (
          SELECT 1 FROM users u WHERE u.id = c.owner_id AND u.deleted_at IS NULL
      )
      -- Members retain access even after the owner unpublishes a collection.
      AND NOT EXISTS (
          SELECT 1 FROM collection_members m
          JOIN users u ON u.id = m.user_id
          WHERE m.collection_id = c.id AND u.deleted_at IS NULL
      );
$$;

SELECT cleanup_orphan_collections();
