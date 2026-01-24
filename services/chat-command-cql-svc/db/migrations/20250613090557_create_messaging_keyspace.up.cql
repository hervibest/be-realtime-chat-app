CREATE KEYSPACE IF NOT EXISTS messaging_service
WITH replication = {
  'class': 'SimpleStrategy',
  'replication_factor': 1
};
