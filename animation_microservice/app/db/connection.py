import psycopg2
from psycopg2.extras import RealDictCursor
from contextlib import contextmanager

class DatabaseConnection:
    def __init__(self, dbname: str, user: str, password: str, host: str = "localhost", port: str = "5432"):
        self.config = {
            "dbname": dbname,
            "user": user,
            "password": password,
            "host": host,
            "port": port
        }

    @contextmanager
    def get_cursor(self):
        conn = psycopg2.connect(**self.config)
        try:
            yield conn.cursor(cursor_factory=RealDictCursor)
            conn.commit()
        except Exception as e:
            conn.rollback()
            raise e
        finally:
            conn.close()
