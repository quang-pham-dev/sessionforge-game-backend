//! Redis integration boundary and production adapter.

use std::sync::{Arc, Mutex};
use std::time::Duration;

use redis::Commands;

use crate::{RedisStore, StoreError};

#[derive(Clone)]
pub struct RedisClient {
    connection: Arc<Mutex<redis::Connection>>,
}

impl RedisClient {
    pub fn connect(url: &str) -> Result<Self, StoreError> {
        let client = redis::Client::open(url).map_err(|error| StoreError(error.to_string()))?;
        let connection = client
            .get_connection()
            .map_err(|error| StoreError(error.to_string()))?;
        Ok(Self {
            connection: Arc::new(Mutex::new(connection)),
        })
    }
}

impl RedisStore for RedisClient {
    fn set(&self, _key: String, _value: String, _ttl: Duration) {}
    fn get(&self, _key: &str) -> Option<String> {
        None
    }
    fn delete(&self, _key: &str) {}

    fn try_set(&self, key: String, value: String, ttl: Duration) -> Result<(), StoreError> {
        self.connection
            .lock()
            .map_err(|error| StoreError(error.to_string()))?
            .set_ex::<_, _, ()>(key, value, ttl.as_secs().max(1))
            .map_err(|error| StoreError(error.to_string()))
    }

    fn try_get(&self, key: &str) -> Result<Option<String>, StoreError> {
        self.connection
            .lock()
            .map_err(|error| StoreError(error.to_string()))?
            .get(key)
            .map_err(|error| StoreError(error.to_string()))
    }

    fn try_delete(&self, key: &str) -> Result<(), StoreError> {
        self.connection
            .lock()
            .map_err(|error| StoreError(error.to_string()))?
            .del::<_, ()>(key)
            .map_err(|error| StoreError(error.to_string()))
    }

    fn claim(&self, key: String, value: String, ttl: Duration) -> Result<bool, StoreError> {
        let mut connection = self
            .connection
            .lock()
            .map_err(|error| StoreError(error.to_string()))?;
        let result: Option<String> = redis::cmd("SET")
            .arg(key)
            .arg(value)
            .arg("NX")
            .arg("EX")
            .arg(ttl.as_secs().max(1))
            .query(&mut *connection)
            .map_err(|error| StoreError(error.to_string()))?;
        Ok(result.is_some())
    }

    fn remove_if_value(&self, key: &str, value: &str) -> Result<bool, StoreError> {
        let mut connection = self
            .connection
            .lock()
            .map_err(|error| StoreError(error.to_string()))?;
        let deleted: i32 = redis::cmd("EVAL")
            .arg("if redis.call('get', KEYS[1]) == ARGV[1] then return redis.call('del', KEYS[1]) else return 0 end")
            .arg(1)
            .arg(key)
            .arg(value)
            .query(&mut *connection)
            .map_err(|error| StoreError(error.to_string()))?;
        Ok(deleted == 1)
    }

    fn ping(&self) -> Result<(), StoreError> {
        let mut connection = self
            .connection
            .lock()
            .map_err(|error| StoreError(error.to_string()))?;
        redis::cmd("PING")
            .query::<String>(&mut *connection)
            .map(|_| ())
            .map_err(|error| StoreError(error.to_string()))
    }
}
