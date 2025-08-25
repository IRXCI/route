package cstm_metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var OrdersIssued = promauto.NewCounter(prometheus.CounterOpts{
	Name: "orders_issued_total",
	Help: "Total number of issued orders",
})
