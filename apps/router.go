package apps

import "github.com/gin-gonic/gin"

func MainRouter(r *gin.Engine) {
	public := r.Group("/get")
	{
		public.GET("/all/prices", GetAllPrice)
		public.GET("/latest/prices", GetLatestPrice)
		public.GET("/filtered/prices", GetFilteredPrices)
	}
}
