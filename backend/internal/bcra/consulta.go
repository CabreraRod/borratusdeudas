package bcra

import (
	"context"

	"golang.org/x/sync/errgroup"

	"github.com/CabreraRod/borratusdeudas/backend/internal/cuit"
)

// New arma la pila de producción: Guarded(Retrying(Client)).
//
//	breaker -> reintentos -> HTTP
//
// El breaker va afuera para que, con el BCRA caído, se responda en
// microsegundos sin gastar reintentos.
func New(cfg Config, rc RetryConfig, bc BreakerConfig) (Fetcher, *Breaker) {
	b := NewBreaker(bc)
	return NewGuarded(NewRetrying(NewClient(cfg), rc), b), b
}

// Reporte junta los tres endpoints para un CUIT.
type Reporte struct {
	Informe   Informe
	Historial Historial
	Cheques   Cheques
	// ChequesErr no es nil si falló solo la consulta de cheques: el reporte
	// igual es útil, y la UI puede avisar que esa parte falta.
	ChequesErr error
}

// Consultar pide los tres endpoints en paralelo. Deudas e Históricas son
// obligatorios: si uno falla, se cancela el resto y se devuelve el error.
// Cheques es opcional. La latencia total es la del más lento (~1,3 s
// Históricas) y no la suma.
func Consultar(ctx context.Context, f Fetcher, id cuit.CUIT) (Reporte, error) {
	var rep Reporte
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) {
		rep.Informe, err = f.Deudas(gctx, id)
		return err
	})
	g.Go(func() (err error) {
		rep.Historial, err = f.Historicas(gctx, id)
		return err
	})

	// Cheques va adentro del grupo aunque nunca lo haga fallar: errgroup cancela
	// gctx apenas Wait termina, y afuera quedaría cancelada si es la más lenta.
	g.Go(func() error {
		rep.Cheques, rep.ChequesErr = f.Cheques(gctx, id)
		return nil
	})

	if err := g.Wait(); err != nil {
		return Reporte{}, err
	}
	return rep, nil
}
