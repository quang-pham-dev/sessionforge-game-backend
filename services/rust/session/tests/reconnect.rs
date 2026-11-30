use sessionforge_session::connection::{OutboundQueue, QueueError};
use sessionforge_session::protocol::ServerMessage;

#[test]
fn slow_client_cannot_block_authoritative_room() {
    let mut queue = OutboundQueue::new(2);
    queue.push(ServerMessage::Ping).unwrap();
    queue.push(ServerMessage::Ping).unwrap();
    assert_eq!(queue.push(ServerMessage::Ping), Err(QueueError::Full));
    assert_eq!(queue.len(), 2);
    assert_eq!(queue.pop(), Some(ServerMessage::Ping));
    queue.push(ServerMessage::Pong).unwrap();
    assert_eq!(queue.len(), 2);
}
