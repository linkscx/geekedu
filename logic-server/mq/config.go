package mq

const (
	// Exchange 名称
	ExchangeGeekEdu = "geekedu.events"

	// Queue 名称
	QueueOrderPaid      = "geekedu.order.paid"
	QueueUserRegistered = "geekedu.user.registered"
	QueueVideoUploaded  = "geekedu.video.uploaded"

	// Routing Key
	RoutingKeyOrderPaid      = "order.paid"
	RoutingKeyOrderCancelled = "order.cancelled"
	RoutingKeyUserRegistered = "user.registered"
	RoutingKeyVideoUploaded  = "video.uploaded"
)
