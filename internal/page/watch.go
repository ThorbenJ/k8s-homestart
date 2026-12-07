package page

import (
	"context"
	"fmt"
	"log"
	"time"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/kubernetes"
)

func runWatches(ctx context.Context, client kubernetes.Interface, cfg Config, st *store) {
	if cfg.LAN.Enabled || cfg.Public.Enabled {
		go retryLoop(ctx, "ingress", func() error { return watchIngress(ctx, client, st) })
	}
	for _, ref := range cfg.CAs {
		ref := ref
		go retryLoop(ctx, "secret "+ref.Namespace+"/"+ref.Name, func() error {
			return watchSecret(ctx, client, ref, st)
		})
	}
}

func retryLoop(ctx context.Context, name string, fn func() error) {
	backoff := time.Second
	for {
		if ctx.Err() != nil {
			return
		}
		err := fn()
		if ctx.Err() != nil {
			return
		}
		log.Printf("%s watch ended: %v", name, err)
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
}

func watchSecret(ctx context.Context, client kubernetes.Interface, ref CARef, st *store) error {
	sel := fields.OneTermEqualSelector("metadata.name", ref.Name).String()
	sec, err := client.CoreV1().Secrets(ref.Namespace).Get(ctx, ref.Name, metav1.GetOptions{})
	if err != nil {
		st.setCA(ref.ID, CABytes{}, err)
		if !apierrors.IsNotFound(err) {
			return err
		}
	} else {
		applySecret(st, ref.ID, sec)
	}
	w, err := client.CoreV1().Secrets(ref.Namespace).Watch(ctx, metav1.ListOptions{
		FieldSelector:   sel,
		ResourceVersion: rv(sec, err),
	})
	if err != nil {
		return err
	}
	defer w.Stop()
	return consume(ctx, w, func(t watch.EventType, obj any) {
		switch t {
		case watch.Added, watch.Modified:
			if sec, ok := obj.(*corev1.Secret); ok {
				applySecret(st, ref.ID, sec)
			}
		case watch.Deleted:
			st.setCA(ref.ID, CABytes{}, fmt.Errorf("secret %s/%s deleted", ref.Namespace, ref.Name))
		}
	})
}

func applySecret(st *store, id string, sec *corev1.Secret) {
	ca, err := parseCA(sec.Data)
	st.setCA(id, ca, err)
}

func watchIngress(ctx context.Context, client kubernetes.Interface, st *store) error {
	list, err := client.NetworkingV1().Ingresses("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}
	for i := range list.Items {
		st.upsertIngress(&list.Items[i])
	}
	w, err := client.NetworkingV1().Ingresses("").Watch(ctx, metav1.ListOptions{
		ResourceVersion: list.ResourceVersion,
	})
	if err != nil {
		return err
	}
	defer w.Stop()
	return consume(ctx, w, func(t watch.EventType, obj any) {
		ing, ok := obj.(*networkingv1.Ingress)
		if !ok {
			return
		}
		switch t {
		case watch.Added, watch.Modified:
			st.upsertIngress(ing)
		case watch.Deleted:
			st.deleteIngress(ing.Namespace, ing.Name)
		}
	})
}

func consume(ctx context.Context, w watch.Interface, fn func(watch.EventType, any)) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case ev, ok := <-w.ResultChan():
			if !ok {
				return fmt.Errorf("watch closed")
			}
			if ev.Type == watch.Error {
				return fmt.Errorf("watch error: %v", ev.Object)
			}
			fn(ev.Type, ev.Object)
		}
	}
}

func rv(sec *corev1.Secret, err error) string {
	if err != nil || sec == nil {
		return ""
	}
	return sec.ResourceVersion
}
